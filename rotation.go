package rlog

import (
	"container/list"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const LOG_FILE_FORMAT = "%d.%s.log"

type FileLogRotation struct {
	// mainLogFile Current running logs
	mainLogFile string
	
	lastIndex int

	// outputPath Path where to save the rotation files
	outputPath string

	// maxBytes Max amount of bites per file log
	maxBytes int64

	// fileCount Amount of rotated files
	fileCount int

	// maxRotationFiles Max amount of rotated files
	maxRotationFiles int

	// logsFileRegistry Stack to keep track the name and time when a the file rotaion
	// to delete later the most old file
	logsFileRegistry *list.List

	timeLayout string

	mux *sync.Mutex
	*os.File
}

func newFileRotation(
	mainLogFile,
	outputPath string,
	maxRotationFiles int,
	maxBytes int64,
	timeLayout string,
) (*FileLogRotation, error) {
	var err error
	err = os.Mkdir(outputPath, 0750)
	if err != nil {
		if !errors.Is(err, os.ErrExist) {
			return nil, err
		}
	}
	mainFile := path.Join(outputPath, mainLogFile)
	var f *os.File
	if existisPath(mainFile) {
		f, err = os.OpenFile(mainFile, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0750)
		if err != nil {
			return nil, fmt.Errorf("error opening the main log file :%w", err)
		}
	} else {
		f, err = os.Create(mainFile)
		if err != nil {
			return nil, fmt.Errorf("error creating the main log file :%w", err)
		}
	}
	lastIndex := 0
	logsFiles, err := parseLogsDir(timeLayout, outputPath)
	if err != nil {
		return nil, fmt.Errorf("error parsing the logs file in %s :%w", outputPath, err)
	}
	fs := list.New()
	for _, l := range logsFiles {
		lastIndex = max(lastIndex, l.Index)
		fs.PushBack(l)
	}

	return &FileLogRotation{
		outputPath:       outputPath,
		File:             f,
		maxBytes:         maxBytes,
		mainLogFile:      mainFile,
		mux:              &sync.Mutex{},
		fileCount:        0,
		maxRotationFiles: maxRotationFiles,
		logsFileRegistry: fs,
		timeLayout:       timeLayout,
		lastIndex:        lastIndex,
	}, nil
}

func (f *FileLogRotation) Write(data []byte) (int, error) {
	stats, err := f.File.Stat()
	if err != nil {
		return -1, err
	}
	if stats.Size() > f.maxBytes {
		f.lastIndex++
		err = f.exportData()
		if err != nil {
			return -1, fmt.Errorf("error exporting the data :%w", err)
		}
		if f.logsFileRegistry.Len() > f.maxRotationFiles {
			back := f.logsFileRegistry.Front()
			err = os.Remove(back.Value.(*LogFile).path)
			if err != nil {
				return -1, fmt.Errorf("error deleting the last rotation file %s", back.Value.(string))
			}
			f.logsFileRegistry.Remove(back)
			err = f.updateLogsIndex()
			if err != nil {
				return -1, err
			}
		}
	}
	n, err := f.File.Write(data)
	if err != nil {
		return n, err
	}
	return n, nil
}

func (f *FileLogRotation) updateLogsIndex() error {
	for e := f.logsFileRegistry.Front(); e != nil; e = e.Next() {
		err := e.Value.(*LogFile).upIndex(f.timeLayout)
		if err != nil {
			return err
		}
	}
	return nil
}

func (f *FileLogRotation) exportData() error {
	oldData, err := io.ReadAll(f.File)
	if err != nil {
		return fmt.Errorf("error reading the file rotation %s :%w", f.File.Name(), err)
	}
	now := time.Now()
	fileName := fmt.Sprintf(LOG_FILE_FORMAT, f.lastIndex, now.Format(f.timeLayout))
	newRotationFile := path.Join(f.outputPath, fileName)
	err = os.WriteFile(newRotationFile, oldData, 0750)
	if err != nil {
		return fmt.Errorf("error creating the export file :%w", err)
	}
	f.logsFileRegistry.PushBack(NewLogFile(f.lastIndex, &now, newRotationFile))
	f.mux.Lock()
	defer f.mux.Unlock()
	err = f.Close()
	if err != nil {
		return fmt.Errorf("error closing the file rotaion when exporting the data :%w", err)
	}
	err = os.Remove(f.mainLogFile)
	if err != nil {
		return fmt.Errorf("error removing the main log file :%w", err)
	}
	f.File, err = os.OpenFile(f.mainLogFile, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0750)
	if err != nil {
		return fmt.Errorf("error recreating the mainLogFile :%w", err)
	}
	return nil
}

func existisPath(path string) bool {
	_, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false
		}
		return false
	}
	return true
}

type LogFile struct {
	Index     int
	TimeStamp *time.Time
	path      string
}

func NewLogFile(index int, date *time.Time, path string) *LogFile {
	return &LogFile{
		path:      path,
		Index:     index,
		TimeStamp: date,
	}
}

// rename the file and increse the index
func (l *LogFile) upIndex(timeLayout string) error {
	l.Index++
	newFile := fmt.Sprintf(LOG_FILE_FORMAT, l.Index, l.TimeStamp.Format(timeLayout))
	dir, _ := filepath.Split(l.path)
	newPath := filepath.Join(dir, newFile)
	err := os.Rename(l.path, newPath)
	if err != nil {
		return err
	}
	l.path = newPath
	return nil
}

func parseLogFile(timeLayout, name string) (*LogFile, error) {
	parts := strings.Split(name, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("the logfile should be compose of 3 parts index.timestamp.log")
	}
	if parts[2] != "log" {
		return nil, fmt.Errorf("the extension of the file is not log")
	}
	index, err := strconv.Atoi(parts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid index of the log file,sould be a number")
	}
	timeStamp, err := time.Parse(timeLayout, parts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid timestamp of the log file")
	}
	return &LogFile{
		Index:     index,
		TimeStamp: &timeStamp,
	}, nil
}

func parseLogsDir(timeLayout, rootPath string) ([]*LogFile, error) {
	fentry, err := os.ReadDir(rootPath)
	if err != nil {
		return nil, fmt.Errorf("error reading the path %s :%w", rootPath, err)
	}
	logsFile := make([]*LogFile, 0)
	for _, entry := range fentry {
		if entry.IsDir() {
			continue
		}
		fileParts := strings.Split(entry.Name(), ".")
		if len(fileParts) != 3 {
			continue
		}
		f, err := parseLogFile(timeLayout, entry.Name())
		if err != nil {
			return nil, fmt.Errorf("error parsing the file %s :%w", entry.Name(), err)
		}
		f.path = filepath.Join(rootPath, entry.Name())
		logsFile = append(logsFile, f)
	}
	return logsFile, nil
}
