package logger_test

import (
	"testing"

	"github.com/ProImpact/rlog"
)

func TestSimpleLoggin(t *testing.T) {
	log := rlog.NewLogger(rlog.NewFileRotation())
	err1 := rlog.Wrap(newErr(), "insuficient credit")

	err := rlog.Wrap(err1, "payment failed").
		WithMetadata("user_id", "some_random_user").
		WithMetadata("location", "US")
	log.Error("error creating the transaction", "request_id", "aqweqasdas0909", "error", err)
}

func newErr() error {
	return rlog.NewErr("error closing the database conection").
		WithMetadata("driver", "postgres")
}
