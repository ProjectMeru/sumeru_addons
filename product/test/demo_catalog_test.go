package test

import (
	"context"

	"sumeru/core/orm"

	"sumeru_addons/product/services"
)

// findOrCreate returns the id of the record matching domain, creating it with
// values when missing.
func findOrCreate(ctx context.Context, model string, domain, values map[string]interface{}) (int, error) {
	if rec, err := orm.SearchOne(ctx, model, domain); err == nil && rec != nil {
		id, _ := orm.CoerceInt64(rec["id"])
		return int(id), nil
	}
	return orm.Create(ctx, orm.RegistryModel(model), values)
}

// ensureDemoVariantCatalog seeds "Demo T-Shirt" (Color x Size, six variants).
// Idempotent.
func ensureDemoVariantCatalog(ctx context.Context) error {
	tmplID, err := findOrCreate(ctx, "product.template",
		map[string]interface{}{"name": "Demo T-Shirt"},
		map[string]interface{}{"name": "Demo T-Shirt", "type": "consu", "list_price": 150000,
			"sale_ok": true, "purchase_ok": true, "active": true})
	if err != nil {
		return err
	}
	attributes := []struct {
		name, display string
		values        map[string]float64
	}{
		{"Color", "radio", map[string]float64{"Red": 0, "Blue": 5000}},
		{"Size", "select", map[string]float64{"S": 0, "M": 0, "L": 10000}},
	}
	for i, a := range attributes {
		attrID, err := findOrCreate(ctx, "product.attribute",
			map[string]interface{}{"name": a.name},
			map[string]interface{}{"name": a.name, "display_type": a.display,
				"create_variant": "always", "sequence": 10 * (i + 1), "active": true})
		if err != nil {
			return err
		}
		for name, extra := range a.values {
			pavID, err := findOrCreate(ctx, "product.attribute.value",
				map[string]interface{}{"attribute_id": attrID, "name": name},
				map[string]interface{}{"attribute_id": attrID, "name": name,
					"default_extra_price": extra, "active": true})
			if err != nil {
				return err
			}
			if _, err := findOrCreate(ctx, "product.template.attribute.value",
				map[string]interface{}{"product_tmpl_id": tmplID, "product_attribute_value_id": pavID},
				map[string]interface{}{"product_tmpl_id": tmplID, "attribute_id": attrID,
					"product_attribute_value_id": pavID, "price_extra": extra, "active": true}); err != nil {
				return err
			}
		}
	}
	_, _, err = services.GenerateVariants(ctx, tmplID)
	return err
}
