//go:build go1.24 && js && wasm

package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"syscall/js"

	"github.com/tbellembois/gochimitheque-wasm/ajax"
	"github.com/tbellembois/gochimitheque-wasm/bstable"
	"github.com/tbellembois/gochimitheque-wasm/globals"
	. "github.com/tbellembois/gochimitheque-wasm/globals"
	"github.com/tbellembois/gochimitheque-wasm/jquery"
	"github.com/tbellembois/gochimitheque-wasm/jsutils"
	"github.com/tbellembois/gochimitheque-wasm/locales"
	"github.com/tbellembois/gochimitheque-wasm/localstorage"
	"github.com/tbellembois/gochimitheque-wasm/types"
	"github.com/tbellembois/gochimitheque-wasm/views/about"
	"github.com/tbellembois/gochimitheque-wasm/views/common"
	"github.com/tbellembois/gochimitheque-wasm/views/entity"
	"github.com/tbellembois/gochimitheque-wasm/views/login"
	"github.com/tbellembois/gochimitheque-wasm/views/menu"
	"github.com/tbellembois/gochimitheque-wasm/views/person"
	"github.com/tbellembois/gochimitheque-wasm/views/product"
	"github.com/tbellembois/gochimitheque-wasm/views/storage"
	"github.com/tbellembois/gochimitheque-wasm/views/storelocation"
	"github.com/tbellembois/gochimitheque-wasm/widgets"

	"github.com/tbellembois/gochimitheque/models"
)

var (
	fullUrl *url.URL
	signal  = make(chan int)
	err     error
)

func keepAlive() {
	for {
		<-signal
	}
}

// Container is a struct passed to the view.
type Container struct {
	PersonEmail    string `json:"PersonEmail"`
	PersonLanguage string `json:"PersonLanguage"`
	PersonID       int    `json:"PersonID"`
	AppURL         string `json:"AppURL"`
	AppPath        string `json:"AppPath"`
	BackURL        string `json:"BackURL"`
	BackPath       string `json:"BackPath"`
	BuildID        string `json:"BuildID"`
	DisableCache   bool   `json:"DisableCache"`
}

func init() {

	fullUrl, err = url.Parse(js.Global().Get("location").Get("href").String())
	if err != nil {
		panic(err)
	}
	URLParameters, err = url.ParseQuery(fullUrl.RawQuery)
	if err != nil {
		panic(err)
	}

	globals.LocalStorage = localstorage.NewLocalStorage()

	globals.BSTableQueryFilter = ajax.SafeQueryFilter{
		QueryFilter: ajax.QueryFilter{},
	}

	// TODO: factorize the js and wasm functions.
	CurrentView = "product"

	var c Container
	cString := js.Global().Get("JSON").Call("stringify", js.Global().Get("c")).String()
	if err = json.Unmarshal([]byte(cString), &c); err != nil {
		panic(err)
	}

	ApplicationProxyPath = c.AppURL + "/app/"
	BackProxyPath = c.AppURL + "/back/"
	HTTPHeaderAcceptLanguage = c.PersonLanguage
	DisableCache = c.DisableCache

	ajax.Ajax{
		URL:    BackProxyPath + "products/precautionarystatements_old",
		Method: "GET",
		Done: func(data js.Value, textStatus string, jqXHR js.Value) {
			// fmt.Println(data.String())

			type DataReceived struct {
				Rows  []models.PrecautionaryStatement
				Total int
			}

			var dataReceived DataReceived
			if err = json.Unmarshal([]byte(data.String()), &dataReceived); err != nil {
				fmt.Println(err)
				jsutils.DisplayGenericErrorMessage()
			}

			var precautionarystatements = dataReceived.Rows

			for _, precautionarystatement := range precautionarystatements {
				globals.DBPrecautionaryStatements = append(globals.DBPrecautionaryStatements,
					types.PrecautionaryStatement{PrecautionaryStatement: &models.PrecautionaryStatement{
						PrecautionaryStatementID:        precautionarystatement.PrecautionaryStatementID,
						PrecautionaryStatementLabel:     precautionarystatement.PrecautionaryStatementLabel,
						PrecautionaryStatementReference: precautionarystatement.PrecautionaryStatementReference,
					}})
			}
		},
		Fail: func(jqXHR js.Value) {

			jsutils.DisplayGenericErrorMessage()

		},
	}.Send()

	ajax.Ajax{
		URL:    BackProxyPath + "products/hazardstatements_old",
		Method: "GET",
		Done: func(data js.Value, textStatus string, jqXHR js.Value) {
			// fmt.Println(data.String())

			type DataReceived struct {
				Rows  []models.HazardStatement
				Total int
			}

			var dataReceived DataReceived
			if err = json.Unmarshal([]byte(data.String()), &dataReceived); err != nil {
				fmt.Println(err)
				jsutils.DisplayGenericErrorMessage()
			}

			var hazardstatements = dataReceived.Rows

			for _, hazardstatement := range hazardstatements {
				globals.DBHazardStatements = append(globals.DBHazardStatements,
					types.HazardStatement{HazardStatement: &models.HazardStatement{
						HazardStatementID:        hazardstatement.HazardStatementID,
						HazardStatementLabel:     hazardstatement.HazardStatementLabel,
						HazardStatementReference: hazardstatement.HazardStatementReference,
					}})
			}
		},
		Fail: func(jqXHR js.Value) {

			jsutils.DisplayGenericErrorMessage()

		},
	}.Send()

	ajax.Ajax{
		URL:    BackProxyPath + "products/symbols_old",
		Method: "GET",
		Done: func(data js.Value, textStatus string, jqXHR js.Value) {
			// fmt.Println(data.String())

			type DataReceived struct {
				Rows  []models.Symbol
				Total int
			}

			var dataReceived DataReceived
			if err = json.Unmarshal([]byte(data.String()), &dataReceived); err != nil {
				fmt.Println(err)
				jsutils.DisplayGenericErrorMessage()
			}

			var symbols = dataReceived.Rows

			for _, symbol := range symbols {
				globals.DBSymbols = append(globals.DBSymbols,
					types.Symbol{Symbol: &models.Symbol{
						SymbolID:    symbol.SymbolID,
						SymbolLabel: symbol.SymbolLabel,
					}})
			}
		},
		Fail: func(jqXHR js.Value) {

			jsutils.DisplayGenericErrorMessage()

		},
	}.Send()

	// Initializing the slices of statements for the magic selector.
	// var (
	// 	r       *csv.Reader
	// 	records [][]string
	// )
	// r = csv.NewReader(strings.NewReader(globals.PRECAUTIONARYSTATEMENT))
	// r.Comma = '\t'
	// if records, err = r.ReadAll(); err != nil {
	// 	panic(err)
	// }
	// // FIXME: we assume here that the id starts by 1 in the DB
	// for id, record := range records {
	// 	_id := int64(id + 1)
	// 	globals.DBPrecautionaryStatements = append(globals.DBPrecautionaryStatements,
	// 		types.PrecautionaryStatement{PrecautionaryStatement: &models.PrecautionaryStatement{
	// 			PrecautionaryStatementID:        &_id,
	// 			PrecautionaryStatementLabel:     record[0],
	// 			PrecautionaryStatementReference: record[1],
	// 		}})
	// }

	// r = csv.NewReader(strings.NewReader(globals.HAZARDSTATEMENT))
	// r.FieldsPerRecord = 3
	// r.Comma = '\t'
	// if records, err = r.ReadAll(); err != nil {
	// 	panic(err)
	// }
	// // FIXME: we assume here that the id starts by 1 in the DB
	// for id, record := range records {
	// 	_id := int64(id + 1)
	// 	globals.DBHazardStatements = append(globals.DBHazardStatements,
	// 		types.HazardStatement{HazardStatement: &models.HazardStatement{
	// 			HazardStatementID:        &_id,
	// 			HazardStatementLabel:     record[0],
	// 			HazardStatementReference: record[1],
	// 		}})
	// }

	// r = csv.NewReader(strings.NewReader(globals.SYMBOLS))
	// r.Comma = '\t'
	// if records, err = r.ReadAll(); err != nil {
	// 	panic(err)
	// }
	// // FIXME: we assume here that the id starts by 1 in the DB
	// for id, record := range records {
	// 	_id := int64(id + 1)
	// 	globals.DBSymbols = append(globals.DBSymbols,
	// 		types.Symbol{Symbol: &models.Symbol{
	// 			SymbolID:    &_id,
	// 			SymbolLabel: record[0],
	// 		}})
	// }

}

func Test(this js.Value, args []js.Value) interface{} {

	return nil

}

func main() {

	// Common actions for all logged pages.
	jquery.Jq("#table").On("load-success.bs.table",
		js.FuncOf(func(this js.Value, args []js.Value) interface{} {
			search := URLParameters.Get("search")
			if search != "" {
				bstable.NewBootstraptable(jquery.Jq("#table"), nil).ResetSearch(search)
			}
			return nil
		}))

	// Test.
	js.Global().Set("Test", js.FuncOf(Test))
	js.Global().Set("Backend_versionInfo", js.FuncOf(about.Backend_versionInfo))

	// Global functions.
	js.Global().Set("Utils_closeEdit", js.FuncOf(jsutils.CloseEdit))
	js.Global().Set("Utils_message", js.FuncOf(jsutils.DisplayMessageWrapper))
	js.Global().Set("Utils_translate", js.FuncOf(locales.TranslateWrapper))

	js.Global().Set("Widgets_permission", js.FuncOf(widgets.PermissionWrapper))
	js.Global().Set("Widgets_title", js.FuncOf(widgets.TitleWrapper))

	// Product/Storage common functions.
	js.Global().Set("Common_SwitchProductStorage", js.FuncOf(common.SwitchProductStorageWrapper))
	js.Global().Set("Common_export", js.FuncOf(common.Export))

	// Product bootstraptable functions.
	js.Global().Set("Product_operateEventsBookmark", js.FuncOf(product.OperateEventsBookmark))
	js.Global().Set("Product_operateEventsStore", js.FuncOf(product.OperateEventsStore))
	js.Global().Set("Product_operateEventsStorages", js.FuncOf(product.OperateEventsStorages))
	js.Global().Set("Product_operateEventsOStorages", js.FuncOf(product.OperateEventsOStorages))
	js.Global().Set("Product_operateEventsEdit", js.FuncOf(product.OperateEventsEdit))
	js.Global().Set("Product_operateEventsDelete", js.FuncOf(product.OperateEventsDelete))
	js.Global().Set("Product_operateEventsSelect", js.FuncOf(product.OperateEventsSelect))
	js.Global().Set("Product_operateEventsTotalStock", js.FuncOf(product.OperateEventsTotalStock))
	js.Global().Set("Product_getTableData", js.FuncOf(product.GetTableData))
	js.Global().Set("Product_dataQueryParams", js.FuncOf(product.DataQueryParams))
	js.Global().Set("Product_detailFormatter", js.FuncOf(product.DetailFormatter))
	js.Global().Set("Product_empirical_formulaFormatter", js.FuncOf(product.EmpiricalformulaFormatter))
	js.Global().Set("Product_twod_formulaFormatter", js.FuncOf(product.TwodformulaFormatter))
	js.Global().Set("Product_nameFormatter", js.FuncOf(product.NameFormatter))
	js.Global().Set("Product_cas_numberFormatter", js.FuncOf(product.CasnumberFormatter))
	js.Global().Set("Product_product_specificityFormatter", js.FuncOf(product.Product_productSpecificityFormatter))
	js.Global().Set("Product_productslFormatter", js.FuncOf(product.Product_productSlFormatter))
	js.Global().Set("Product_operateFormatter", js.FuncOf(product.OperateFormatter))
	js.Global().Set("Product_addProducer", js.FuncOf(product.AddProducer))
	js.Global().Set("Product_addSupplier", js.FuncOf(product.AddSupplier))

	js.Global().Set("Product_linearToEmpirical", js.FuncOf(product.LinearToEmpirical))
	js.Global().Set("Product_noCas", js.FuncOf(product.NoCas))
	js.Global().Set("Product_noEmpiricalFormula", js.FuncOf(product.NoEmpiricalFormula))
	js.Global().Set("Product_magic", js.FuncOf(product.Magic))
	js.Global().Set("Product_howToMagicalSelector", js.FuncOf(product.HowToMagicalSelector))

	js.Global().Set("Product_pubchemSearch", js.FuncOf(product.PubchemSearch))
	// js.Global().Set("Product_pubchemGetCompoundByName", js.FuncOf(product.PubchemGetCompoundByName))
	js.Global().Set("Product_pubchemGetProductByName", js.FuncOf(product.PubchemGetProductByName))
	js.Global().Set("Product_pubchemCreateProduct", js.FuncOf(product.PubchemCreateProduct))
	js.Global().Set("Product_pubchemUpdateProduct", js.FuncOf(product.PubchemUpdateProduct))

	js.Global().Set("Common_search", js.FuncOf(jsutils.Search))
	js.Global().Set("Common_clearSearch", js.FuncOf(jsutils.ClearSearch))

	js.Global().Set("Product_saveProduct", js.FuncOf(product.SaveProduct))

	// Product page load callbacks.
	js.Global().Set("Product_listBookmark", js.FuncOf(product.Product_listBookmarkCallback))
	js.Global().Set("Product_list", js.FuncOf(product.Product_listCallback))
	js.Global().Set("Product_create", js.FuncOf(product.ProductCreateCallbackWrapper))

	// Storage bootstraptable functions.
	js.Global().Set("Storage_getTableData", js.FuncOf(storage.GetTableData))
	js.Global().Set("Storage_dataQueryParams", js.FuncOf(storage.DataQueryParams))
	js.Global().Set("Storage_detailFormatter", js.FuncOf(storage.DetailFormatter))
	js.Global().Set("Storage_productFormatter", js.FuncOf(storage.Storage_productFormatter))
	js.Global().Set("Storage_batchnumberFormatter", js.FuncOf(storage.Storage_batchnumberFormatter))
	js.Global().Set("Storage_modificationdateFormatter", js.FuncOf(storage.Storage_modificationdateFormatter))
	js.Global().Set("Storage_store_locationFormatter", js.FuncOf(storage.Storage_storelocationFormatter))
	js.Global().Set("Storage_quantityFormatter", js.FuncOf(storage.Storage_quantityFormatter))
	js.Global().Set("Storage_barecodeFormatter", js.FuncOf(storage.Storage_barecodeFormatter))
	js.Global().Set("Storage_operateFormatter", js.FuncOf(storage.Storage_operateFormatter))
	js.Global().Set("Storage_operateEventsRestore", js.FuncOf(storage.Storage_operateEventsRestore))
	js.Global().Set("Storage_operateEventsClone", js.FuncOf(storage.Storage_operateEventsClone))
	js.Global().Set("Storage_operateEventsHistory", js.FuncOf(storage.Storage_operateEventsHistory))
	js.Global().Set("Storage_operateEventsBorrow", js.FuncOf(storage.Storage_operateEventsBorrow))
	js.Global().Set("Storage_operateEventsEdit", js.FuncOf(storage.Storage_operateEventsEdit))
	js.Global().Set("Storage_operateEventsArchive", js.FuncOf(storage.Storage_operateEventsArchive))
	js.Global().Set("Storage_operateEventsDelete", js.FuncOf(storage.Storage_operateEventsDelete))

	js.Global().Set("Storage_saveStorage", js.FuncOf(storage.SaveStorage))
	js.Global().Set("Storage_saveBorrowing", js.FuncOf(storage.SaveBorrowing))

	js.Global().Set("Storage_scanQRdone", js.FuncOf(storage.ScanQRdone))

	// Storage page load callbacks.
	js.Global().Set("Storage_list", js.FuncOf(storage.Storage_listCallback))

	// Entity bootstraptable functions.
	js.Global().Set("Entity_operateEventsStorelocations", js.FuncOf(entity.OperateEventsStorelocations))
	js.Global().Set("Entity_operateEventsMembers", js.FuncOf(entity.OperateEventsMembers))
	js.Global().Set("Entity_operateEventsEdit", js.FuncOf(entity.OperateEventsEdit))
	js.Global().Set("Entity_operateEventsDelete", js.FuncOf(entity.OperateEventsDelete))
	js.Global().Set("Entity_getTableData", js.FuncOf(entity.GetTableData))
	js.Global().Set("Entity_nameFormatter", js.FuncOf(entity.NameFormatter))
	js.Global().Set("Entity_managersFormatter", js.FuncOf(entity.ManagersFormatter))
	js.Global().Set("Entity_operateFormatter", js.FuncOf(entity.OperateFormatter))
	js.Global().Set("Entity_saveEntity", js.FuncOf(entity.SaveEntity))

	// Entity page load callbacks.
	js.Global().Set("Entity_list", js.FuncOf(entity.Entity_listCallback))
	js.Global().Set("Entity_create", js.FuncOf(entity.Entity_createCallBack))

	// StoreLocation bootstraptable functions.
	js.Global().Set("StoreLocation_operateEventsEdit", js.FuncOf(storelocation.OperateEventsEdit))
	js.Global().Set("StoreLocation_operateEventsDelete", js.FuncOf(storelocation.OperateEventsDelete))
	js.Global().Set("StoreLocation_getTableData", js.FuncOf(storelocation.GetTableData))
	js.Global().Set("StoreLocation_operateFormatter", js.FuncOf(storelocation.OperateFormatter))
	js.Global().Set("StoreLocation_colorFormatter", js.FuncOf(storelocation.ColorFormatter))
	js.Global().Set("StoreLocation_canStoreFormatter", js.FuncOf(storelocation.CanStoreFormatter))
	js.Global().Set("StoreLocation_storeLocationFormatter", js.FuncOf(storelocation.StoreLocationFormatter))
	js.Global().Set("StoreLocation_fullPathFormatter", js.FuncOf(storelocation.StoreLocationFullPathFormatter))
	js.Global().Set("StoreLocation_saveStoreLocation", js.FuncOf(storelocation.SaveStoreLocation))
	js.Global().Set("StoreLocation_dataQueryParams", js.FuncOf(storelocation.DataQueryParams))

	// StoreLocation page load callbacks.
	js.Global().Set("StoreLocation_list", js.FuncOf(storelocation.StoreLocation_listCallback))
	js.Global().Set("StoreLocation_create", js.FuncOf(storelocation.StoreLocation_createCallBack))

	// Person bootstraptable functions.
	js.Global().Set("Person_operateEventsEdit", js.FuncOf(person.OperateEventsEdit))
	js.Global().Set("Person_operateEventsDelete", js.FuncOf(person.OperateEventsDelete))
	js.Global().Set("Person_getTableData", js.FuncOf(person.GetTableData))
	js.Global().Set("Person_savePerson", js.FuncOf(person.SavePerson))
	js.Global().Set("Person_dataQueryParams", js.FuncOf(person.DataQueryParams))
	js.Global().Set("Person_operateFormatter", js.FuncOf(person.OperateFormatter))
	js.Global().Set("Person_selectAllEntity", js.FuncOf(person.SelectAllEntity))
	js.Global().Set("Person_memberofFormatter", js.FuncOf(person.MemberOfFormatter))
	js.Global().Set("Person_managerofFormatter", js.FuncOf(person.ManagerOfFormatter))

	// Person page load callbacks.
	js.Global().Set("Person_list", js.FuncOf(person.Person_listCallback))
	js.Global().Set("Person_create", js.FuncOf(person.Person_createCallBack))

	// About
	js.Global().Set("About_list", js.FuncOf(about.About_listCallback))

	// Menu
	js.Global().Set("Menu_loadContent", js.FuncOf(menu.LoadContentWrapper))

	jquery.Jq("#loading").Remove()
	jquery.Jq("div.container").RemoveClass("invisible")

	// Startup messages
	jsutils.DisplaySuccessMessage(locales.Translate("wasm_loaded", HTTPHeaderAcceptLanguage))
	message := URLParameters.Get("message")
	if message != "" {
		jsutils.DisplaySuccessMessage(message)
	}

	// Load login page.
	loginCallbackWrapper := func(args ...interface{}) {
		login.Login_listCallback(js.Null(), nil)
	}

	jsutils.LoadContent("div#content", "login", fmt.Sprintf("%slogin", ApplicationProxyPath), loginCallbackWrapper)

	// l := js.Global().Get("window").Get("location").Get("search")
	// if l.String() == "?auth=true" {
	// 	login.AfterLogin_listCallback(js.Null(), nil)
	// }
	// jsutils.LoadContent("div#content", "login", fmt.Sprintf("%slogin", ApplicationProxyPath), afterLoginCallbackWrapper)

	fmt.Println("wasm loaded")
	fmt.Println("ApplicationProxyPath:" + ApplicationProxyPath)
	fmt.Println("BackProxyPath:" + BackProxyPath)

	// Call the ping handler to see if if are already authenticated.
	// ajax.Ajax{
	// 	URL:    fmt.Sprintf("%sauthenticated", BackProxyPath),
	// 	Method: "get",
	// 	Done: func(data js.Value) {
	// 		js.Global().Get("console").Call("log", fmt.Sprint("done"))

	// 		login.AfterLogin_listCallback(js.Null(), nil)
	// 	},
	// 	Fail: func(jqXHR js.Value) {
	// 		js.Global().Get("console").Call("log", fmt.Sprint("fail"))

	// 		loginCallbackWrapper := func(args ...interface{}) {
	// 			login.Login_listCallback(js.Null(), nil)
	// 		}
	// 		jsutils.LoadContent("div#content", "login", fmt.Sprintf("%slogin", ApplicationProxyPath), loginCallbackWrapper)
	// 	},
	// }.Send()

	keepAlive()

}
