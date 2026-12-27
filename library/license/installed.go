package license

import (
	"github.com/admpub/log"
	"github.com/coscms/webcore/library/restclient"
	"github.com/webx-top/echo"
	"github.com/webx-top/echo/code"
)

func ReportInstalled() {
	defer func() {
		if r := recover(); r != nil {
			log.Warn(`failed to report installed: `, r)
		}
	}()
	surl := TrackerURL()
	if len(surl) == 0 {
		return
	}
	machineID, err := MachineID()
	if err != nil {
		log.Warn(`failed to get machine ID: `, err)
		return
	}
	client := restclient.RestyRetryable()
	client.SetHeader("Accept", "application/json")
	client.SetHeader("User-Agent", MakeUserAgent())
	client.SetFormData(map[string]string{
		`machineId`: machineID,
		`report`:    `install`,
	})
	result := &echo.RawData{}
	client.SetResult(result)
	response, err := client.Post(surl)
	if err != nil {
		log.Warn(`failed to report installed: `, err)
		return
	}
	if response == nil {
		log.Warn(`failed to report installed: connection failed`)
		return
	}
	if response.IsError() {
		log.Warn(`failed to report installed: `, response.Status())
		return
	}
	if result.Code.Fail() {
		if !result.Code.Is(code.DataAlreadyExists) {
			log.Warnf(`failed to report installed: %s, %s`, result.String(), surl)
		}
		return
	}
	// println(`reported installed successfully:`, response.String())
	log.Debug(`reported installed successfully`)
}
