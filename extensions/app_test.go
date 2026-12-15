package testextensionapp

import (
	"testing"

	"github.com/hansjlachmann/goeasyerp/backend/apptest"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/extensions"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/types"
	gtables "github.com/hansjlachmann/goeasyerp/backend/generated/tables"
)

// appID is the app's id (application.yaml)
const appID = "c7c1e38d-51b4-453d-97ad-32fd54456d4b"

// newCompany is a company of the test's own with the app installed and the category RETAIL
func newCompany(t *testing.T) *apptest.Company {
	t.Helper()
	c := apptest.New(t, apptest.App(appID, Register))
	cat := gtables.NewTEACustomerCategory(c)
	cat.Code = "RETAIL"
	cat.Description = "Retail customers"
	err := cat.InsertOrError(true)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// insertRetailCustomer inserts the customer C1 in the category RETAIL
func insertRetailCustomer(t *testing.T, c *apptest.Company) *gtables.Customer {
	t.Helper()
	cust := gtables.NewCustomer(c)
	cust.No = "C1"
	err := cust.InsertOrError(false)
	if err != nil {
		t.Fatal(err)
	}
	err = cust.Validate("tea_customer_category_code", types.Code("RETAIL"))
	if err != nil {
		t.Fatalf("an existing category was refused: %v", err)
	}
	err = cust.ModifyOrError(true)
	if err != nil {
		t.Fatal(err)
	}
	return cust
}

// storedCategory is the category code saved on the customer C1
func storedCategory(t *testing.T, c *apptest.Company) types.Code {
	t.Helper()
	cust := gtables.NewCustomer(c)
	err := cust.GetOrError(types.Code("C1"))
	if err != nil {
		t.Fatal(err)
	}
	return cust.Tea_customer_category_code
}

// A category is stored with its code and description, and its code is the primary key
func TestCategoryTable(t *testing.T) {
	c := newCompany(t)

	cat := gtables.NewTEACustomerCategory(c)
	err := cat.GetOrError(types.Code("RETAIL"))
	if err != nil {
		t.Fatal(err)
	}
	if cat.Description != "Retail customers" {
		t.Errorf("description %q", cat.Description)
	}

	dup := gtables.NewTEACustomerCategory(c)
	dup.Code = "RETAIL"
	if dup.Insert(true) {
		t.Error("a second category with the same code was accepted")
	}
}

// The Customer's category code is saved with the customer, and must be a category that exists
func TestCustomerCategoryField(t *testing.T) {
	c := newCompany(t)
	cust := insertRetailCustomer(t, c)
	if code := storedCategory(t, c); code != "RETAIL" {
		t.Errorf("category code %q, want RETAIL", code)
	}
	if cust.Validate("tea_customer_category_code", types.Code("MISSING")) == nil {
		t.Error("a category that does not exist was accepted")
	}
}

// Disabled (Installed Apps), the app's data stays, the customer can still be saved and the
// app's field is no longer checked against the categories
func TestDisabledAppKeepsData(t *testing.T) {
	c := newCompany(t)
	cust := insertRetailCustomer(t, c)

	extensions.SetDisabled(appID)
	cust.Name = "Changed while disabled"
	err := cust.ModifyOrError(true)
	if err != nil {
		t.Fatalf("modify with the app disabled: %v", err)
	}
	if code := storedCategory(t, c); code != "RETAIL" {
		t.Errorf("the app's data is gone: %q", code)
	}
	err = cust.Validate("tea_customer_category_code", types.Code("MISSING"))
	if err != nil {
		t.Errorf("the disabled app's relation check ran: %v", err)
	}
}
