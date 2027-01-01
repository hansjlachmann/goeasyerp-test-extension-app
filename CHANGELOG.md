# Changelog

## 1.0.3

Needs GoEasyERP base application 0.1.242 or later, the release it is tested against. What the app
adds is unchanged.

- The app now has a licence: MIT.
- The publisher is ERP Development AS.

## 1.0.2

Needs GoEasyERP base application 0.1.242 or later, the release it is tested against. What the app
adds is unchanged.

### CI

- Built and tested against 0.1.242, which checks extension apps more strictly.
- CI follows the app template again: the app's code is type-checked against the app API, as an
  installation's build does.

## 1.0.1

Needs GoEasyERP base application 0.1.229 or later, the release it is tested against. What the app
adds is unchanged.

### Tests and CI

- The tests use the base's test helper (`backend/apptest`): no C compiler needed. The disabled
  app's test also checks that the category relation is no longer checked.
- CI follows the app template: the app audit, every text in every language, and a release tag must
  match the version.

## 1.0.0

First release. Needs GoEasyERP base application 0.1.161 or later.

### Features

- Table **Customer Category** (50100) with Code and Description, and the list page
  **Customer Categories**, in the main menu under Sales after Customers.
- Field **Customer Category Code** on Customer, related to Customer Category, on the Customer Card
  (General section) and as a column in the Customer List.
- Texts in en-US, nb-NO and da-DK.

### Tests and CI

- Go tests for the category table, the Customer field and the disabled app.
- CI merges the app into the base release, builds it and runs the base's checks, the app's tests,
  `go vet` and `gofmt`.
