//go:build go1.24 && js && wasm

package about

import (
	"fmt"
	"strings"
	"syscall/js"

	"github.com/tbellembois/gochimitheque-wasm/ajax"
	"github.com/tbellembois/gochimitheque-wasm/globals"
	"github.com/tbellembois/gochimitheque-wasm/jquery"
	"github.com/tbellembois/gochimitheque-wasm/jsutils"
)

func About_listCallback(this js.Value, args []js.Value) interface{} {

	jquery.Jq("#searchbar").Hide()
	jquery.Jq("#actions").Hide()

	return nil

}

func Backend_versionInfo(this js.Value, args []js.Value) interface{} {

	ajaxURL := fmt.Sprintf("%sversioninfo", globals.BackProxyPath)
	ajaxMethod := "get"

	ajax.Ajax{
		URL:    ajaxURL,
		Method: ajaxMethod,
		Done: func(data js.Value, textStatus string, jqXHR js.Value) {

			raw_data := data.String()
			raw_data = strings.Replace(raw_data, `\`, ``, 0)

			jquery.Jq("div#backversion").Empty()
			jquery.Jq("div#backversion").Append(`<pre>` + raw_data + `</pre>`)

		},
		Fail: func(jqXHR js.Value) {

			jsutils.DisplayGenericErrorMessage()

		},
	}.Send()

	return nil
}
