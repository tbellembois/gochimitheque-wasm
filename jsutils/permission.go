//go:build go1.24 && js && wasm

package jsutils

import (
	"fmt"
	"syscall/js"

	"github.com/tbellembois/gochimitheque-wasm/ajax"
	. "github.com/tbellembois/gochimitheque-wasm/globals"
)

var (
	// Semaphore to limit concurrent AJAX requests
	maxConcurrentRequests = make(chan struct{}, 5) // Limit to 5 concurrent requests
)

func HasPermission(item, id, method string, done, fail func()) {
	cacheKey := fmt.Sprintf("%s:%s:%s", item, id, method)
	cachedPermission := LocalStorage.GetItem(cacheKey)

	if !DisableCache && cachedPermission != "" {
		if cachedPermission == "true" {
			done()
		} else {
			fail()
		}
		return
	}

	go func() {
		maxConcurrentRequests <- struct{}{} // Acquire a slot
		defer func() {
			<-maxConcurrentRequests // Release the slot
		}()

		var url string
		if id != "" {
			url = BackProxyPath + "f/" + item + "/" + id
		} else {
			url = BackProxyPath + "f/" + item
		}

		ajaxDone := func(data js.Value, textStatus string, jqXHR js.Value) {
			LocalStorage.SetItem(cacheKey, "true")
			done()
		}
		ajaxFail := func(data js.Value) {
			LocalStorage.SetItem(cacheKey, "false")
			fail()
		}

		ajaxReq := ajax.Ajax{
			URL:    url,
			Method: method,
			Done:   ajaxDone,
			Fail:   ajaxFail,
		}

		ajaxReq.Send()
	}()
}
