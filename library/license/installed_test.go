package license

import (
	"testing"

	"github.com/admpub/log"
)

func TestReportInstalled(t *testing.T) {
	defer log.Close()
	version = `0.0.1`
	packageName = `free`
	ReportInstalled()
}
