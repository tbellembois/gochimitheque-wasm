//go:build go1.24 && js && wasm

package person

import (
	"fmt"
	"strconv"
	"syscall/js"

	"github.com/rocketlaunchr/react/forks/encoding/json"
	"github.com/tbellembois/gochimitheque-wasm/ajax"
	"github.com/tbellembois/gochimitheque-wasm/globals"
	. "github.com/tbellembois/gochimitheque-wasm/globals"
	"github.com/tbellembois/gochimitheque-wasm/jquery"
	"github.com/tbellembois/gochimitheque-wasm/jsutils"
	"github.com/tbellembois/gochimitheque-wasm/select2"
	"github.com/tbellembois/gochimitheque-wasm/types"
	. "github.com/tbellembois/gochimitheque-wasm/types"
	"github.com/tbellembois/gochimitheque-wasm/validate"
	"github.com/tbellembois/gochimitheque-wasm/widgets"
	"github.com/tbellembois/gochimitheque/models"
	"honnef.co/go/js/dom/v2"
)

// populatePermission checks the permissions radios in the person edition page.
//
// The permissions are (see PERMISSIONS.md of the backend):
//   - w on the products, without entity;
//   - r on the rproducts (restricted products), without entity;
//   - r or w on the storages of an entity.
//
// Reading the products is the default of the members, not a permission.
func populatePermission(permissions []types.Permission, managedEntitiesIds map[int64]string) {

	Doc := dom.GetWindow().Document()

	check := func(id string) {
		if input := Doc.GetElementByID(id); input != nil {
			input.(*dom.HTMLInputElement).SetChecked(true)
		}
	}

	// unchecking all permissions
	for _, e := range Doc.GetElementsByClassName("perm") {
		e.(*dom.HTMLInputElement).RemoveAttribute("checked")
	}

	// setting all permissions at none by defaut
	for _, e := range Doc.GetElementsByClassName("permn") {
		e.(*dom.HTMLInputElement).SetChecked(true)
	}
	// the members read the products
	check("permrproducts-1")

	// then setting up the person permissions
	for _, p := range permissions {

		switch {
		case p.PermissionItem == "products" && p.PermissionName == "w":
			check("permwproducts-1")
		case p.PermissionItem == "rproducts" && p.PermissionName == "r":
			check("permrrproducts-1")
		case p.PermissionItem == "storages" && p.PermissionEntity != nil:
			if _, ok := managedEntitiesIds[*p.PermissionEntity]; ok {
				continue
			}
			check(fmt.Sprintf("perm%sstorages%d", p.PermissionName, *p.PermissionEntity))
		}
	}

}

func SelectAllEntity(this js.Value, args []js.Value) interface{} {

	url := fmt.Sprintf("%sentities", BackProxyPath)
	method := "get"

	done := func(data js.Value, textStatus string, jqXHR js.Value) {

		var (
			entities Entities
			err      error
		)

		if err = json.Unmarshal([]byte(data.String()), &entities); err != nil {
			fmt.Println(err)
			return
		}

		jquery.Jq("#permissions").SetHtml("")

		select2Entities := select2.NewSelect2(jquery.Jq("select#entities"), nil)
		select2Entities.Select2Clear()
		for _, entity := range entities.Rows {

			select2Entities.Select2AppendOption(
				widgets.NewOption(widgets.OptionAttributes{
					Text:            entity.EntityName,
					Value:           strconv.Itoa(int(*entity.EntityID)),
					DefaultSelected: true,
					Selected:        true,
				}).HTMLElement.OuterHTML())

			jquery.Jq("#permissions").Append(widgets.Permission(*entity.EntityID, entity.EntityName, false).OuterHTML())

		}

		jquery.Jq("button#selectAllEntity").SetProp("disabled", false)
		jquery.Jq("#selectAllPermissions").Show()

	}
	fail := func(data js.Value) {

		jsutils.DisplayGenericErrorMessage()

	}

	jquery.Jq("button#selectAllEntity").SetProp("disabled", true)

	ajax.Ajax{
		Method: method,
		URL:    url,
		Done:   done,
		Fail:   fail,
	}.Send()

	return nil

}

func FillInPersonForm(p Person, id string) {

	// js.Global().Get("console").Call("log", fmt.Sprintf("%#v", p))

	type Permissions []Permission
	type Entities []Entity

	var (
		// wg                        sync.WaitGroup
		// entities, managedEntities Entities
		managedEntitiesIds map[int64]string
		permissions        Permissions
	// err                       error
	)

	if p.ManagedEntities != nil && len(p.ManagedEntities) > 0 {
		managedEntitiesIds = make(map[int64]string)
		for _, entity := range p.ManagedEntities {
			managedEntitiesIds[*entity.EntityID] = entity.EntityName
		}
	}

	if p.Permissions != nil && len(p.Permissions) > 0 {
		for _, permission := range p.Permissions {
			permissions = append(permissions, Permission{Permission: permission})
		}
	}

	select2Entities := select2.NewSelect2(jquery.Jq("select#entities"), nil)
	select2Entities.Select2Clear()

	jquery.Jq("#permissions").Empty()

	// Getting the entities the person is manager of.
	// wg.Add(1)
	// go func() {
	//
	// 	ajax.Ajax{
	// 		URL:    fmt.Sprintf("%speople/%d/manageentities", ApplicationProxyPath, p.PersonID),
	// 		Method: "get",
	// 		Done: func(data js.Value) {
	// 			if err = json.Unmarshal([]byte(data.String()), &managedEntities); err != nil {
	// 				fmt.Println(err)
	// 				jsutils.DisplayGenericErrorMessage()
	// 			}
	// 			for _, entity := range managedEntities {
	// 				managedEntitiesIds[entity.EntityID] = entity.EntityName
	// 			}
	// 			wg.Done()
	// 		},
	// 		Fail: func(jqXHR js.Value) {
	// 			jsutils.DisplayGenericErrorMessage()
	// 			wg.Done()
	// 		},
	// 	}.Send()
	//
	// }()

	// Getting the person permissions.
	// wg.Add(1)
	// go func() {
	//
	// 	ajax.Ajax{
	// 		URL:    fmt.Sprintf("%speople/%d/permissions", ApplicationProxyPath, p.PersonID),
	// 		Method: "get",
	// 		Done: func(data js.Value) {
	// 			if err = json.Unmarshal([]byte(data.String()), &permissions); err != nil {
	// 				fmt.Println(err)
	// 				jsutils.DisplayGenericErrorMessage()
	// 			}
	// 			wg.Done()
	// 		},
	// 		Fail: func(jqXHR js.Value) {
	// 			jsutils.DisplayGenericErrorMessage()
	// 			wg.Done()
	// 		},
	// 	}.Send()
	//
	// }()

	// Getting the person entities.
	// wg.Add(1)
	// go func() {
	//
	// 	ajax.Ajax{
	// 		URL:    fmt.Sprintf("%speople/%d/entities", ApplicationProxyPath, p.PersonID),
	// 		Method: "get",
	// 		Done: func(data js.Value) {
	// 			if err = json.Unmarshal([]byte(data.String()), &entities); err != nil {
	// 				fmt.Println(err)
	// 				jsutils.DisplayGenericErrorMessage()
	// 			}
	// 			wg.Done()
	// 		},
	// 		Fail: func(jqXHR js.Value) {
	// 			jsutils.DisplayGenericErrorMessage()
	// 			wg.Done()
	// 		},
	// 	}.Send()
	//
	// }()
	//
	// wg.Wait()
	jquery.Jq(fmt.Sprintf("#%s #person_id", id)).SetVal(*p.PersonID)
	jquery.Jq(fmt.Sprintf("#%s #person_email", id)).SetVal(p.PersonEmail)
	jquery.Jq(fmt.Sprintf("#%s #person_password", id)).SetVal("")

	// Appending managed entities in hidden inputs for further use.
	jquery.Jq(fmt.Sprintf("#%s option.manageentities", id)).Remove()
	for _, entity := range p.ManagedEntities {
		option := widgets.NewOption(widgets.OptionAttributes{
			BaseAttributes: widgets.BaseAttributes{
				Classes: []string{"manageentities"},
				Attributes: map[string]string{
					"type": "hidden",
				},
			},
			Value: strconv.Itoa(int(*entity.EntityID)),
		})
		jquery.Jq("form#person").Append(option.OuterHTML())
	}

	// Populating the entities select2.
	for _, entity := range p.Entities {
		select2Entities.Select2AppendOption(
			widgets.NewOption(widgets.OptionAttributes{
				Text:            entity.EntityName,
				Value:           strconv.Itoa(int(*entity.EntityID)),
				DefaultSelected: true,
				Selected:        true,
			}).HTMLElement.OuterHTML())
	}

	// Adding a permission widget for each entity
	// except for managed entities.
	for _, entity := range p.Entities {
		if _, ok := managedEntitiesIds[*entity.EntityID]; !ok {
			jquery.Jq("#permissions").Append(widgets.Permission(*entity.EntityID, entity.EntityName, false).OuterHTML())
		}
	}

	// Populating the permissions widget.
	populatePermission(permissions, managedEntitiesIds)

	if len(p.ManagedEntities) > 0 {
		jquery.Jq("#permwproducts-1").SetProp("checked", true)
		jquery.Jq("#permrrproducts-1").SetProp("checked", true)
		jquery.Jq("#permissionsproducts input").SetAttr("disabled", "disabled")
		jquery.Jq("#permissionsrproducts input").SetAttr("disabled", "disabled")
	}

}

func SavePerson(this js.Value, args []js.Value) interface{} {

	var (
		ajaxURL, ajaxMethod string
		dataBytes           []byte
		person              *Person
		err                 error
	)

	if !validate.NewValidate(jquery.Jq("#person"), nil).Valid() {
		return nil
	}

	// Empty (not nil) slices: they are marshalled as [] and not null, the
	// backend requires both lists (an empty list removes them).
	person = &Person{Person: &models.Person{
		Entities:    []*models.Entity{},
		Permissions: []*models.Permission{},
	}}

	if jquery.Jq("input#person_id").GetVal().Truthy() {
		var _person_id int
		if _person_id, err = strconv.Atoi(jquery.Jq("input#person_id").GetVal().String()); err != nil {
			fmt.Println("person_id:" + err.Error())
			return nil
		}
		_person_id_64 := int64(_person_id)
		person.PersonID = &_person_id_64
	}

	person.PersonEmail = jquery.Jq("input#person_email").GetVal().String()

	select2Entities := select2.NewSelect2(jquery.Jq("select#entities"), nil)

	for _, select2Item := range select2Entities.Select2Data() {
		entity := &models.Entity{}
		var _entity_id int
		if _entity_id, err = strconv.Atoi(select2Item.Id); err != nil {
			fmt.Println("entity_id:" + err.Error())
			return nil
		}
		_entity_id_64 := int64(_entity_id)
		entity.EntityID = &_entity_id_64
		entity.EntityName = select2Item.Text

		person.Entities = append(person.Entities, entity)
	}

	// A manager's rights on the products and on their managed entities come
	// from their role: they only have storages permissions, on the entities
	// they do not manage. A person with no entity has no permission.
	managedEntityIds := map[int64]bool{}
	managedEntities := jquery.Jq("form#person option.manageentities").Object
	for i := 0; i < managedEntities.Length(); i++ {
		var _managed_entity_id int
		if _managed_entity_id, err = strconv.Atoi(managedEntities.Index(i).Call("getAttribute", "value").String()); err != nil {
			fmt.Println("managed_entity_id:" + err.Error())
			return nil
		}
		managedEntityIds[int64(_managed_entity_id)] = true
	}
	isManager := len(managedEntityIds) > 0

	permissions := jquery.Jq("div#content input[type=radio]:checked").Object
	for i := 0; i < permissions.Length() && len(person.Entities) > 0; i++ {
		permission := &models.Permission{}

		permission.PermissionName = permissions.Index(i).Call("getAttribute", "perm_name").String()
		permission.PermissionItem = permissions.Index(i).Call("getAttribute", "item_name").String()
		entityId := permissions.Index(i).Call("getAttribute", "entity_id").String()

		var _entity_id int
		if _entity_id, err = strconv.Atoi(entityId); err != nil {
			fmt.Println("permission_entity_id:" + err.Error())
			return nil
		}
		_entity_id_64 := int64(_entity_id)
		if _entity_id_64 != -1 {
			permission.PermissionEntity = &_entity_id_64
		}

		// Only the permissions accepted by the backend: w on the products,
		// r on the rproducts, and r or w on the storages of an entity.
		// "n" (none) and r on the products (the members default) are not
		// permissions.
		valid := false
		switch permission.PermissionItem {
		case "products":
			valid = !isManager && permission.PermissionName == "w" && permission.PermissionEntity == nil
		case "rproducts":
			valid = !isManager && permission.PermissionName == "r" && permission.PermissionEntity == nil
		case "storages":
			valid = (permission.PermissionName == "r" || permission.PermissionName == "w") && permission.PermissionEntity != nil && !managedEntityIds[*permission.PermissionEntity]
		}
		if !valid {
			continue
		}

		person.Permissions = append(person.Permissions, permission)
	}

	if dataBytes, err = json.Marshal(person); err != nil {
		fmt.Println(err)
		return nil
	}

	if jquery.Jq("form#person input#person_id").Object.Length() > 0 {
		ajaxURL = fmt.Sprintf("%speople/%d", BackProxyPath, *person.PersonID)
		ajaxMethod = "put"
	} else {
		ajaxURL = fmt.Sprintf("%speople", BackProxyPath)
		ajaxMethod = "post"
	}

	ajax.Ajax{
		URL:    ajaxURL,
		Method: ajaxMethod,
		Data:   dataBytes,
		Done: func(data js.Value, textStatus string, jqXHR js.Value) {

			globals.LocalStorage.Clear()

			// var (
			// 	person Person
			// 	err    error
			// )

			// if err = json.Unmarshal([]byte(data.String()), &person); err != nil {
			// 	fmt.Println(err)
			// 	return
			// }

			// TODO: use personId for redirection
			href := fmt.Sprintf("%sv/people", ApplicationProxyPath)
			jsutils.ClearSearch(js.Null(), nil)
			jsutils.LoadContent("div#content", "person", href, Person_SaveCallback, person.PersonEmail)

		},
		Fail: func(jqXHR js.Value) {

			jsutils.DisplayGenericErrorMessage()

		},
	}.Send()

	return nil

}
