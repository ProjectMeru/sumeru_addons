package test

import (
	"testing"

	"sumeru/core/orm"

	"sumeru_addons/product/services"
)

// TestApplyIgnoresNeverAttribute: a create_variant=never value is chosen in the
// configurator but must not be part of the variant combination.
func TestApplyIgnoresNeverAttribute(t *testing.T) {
	ctx := bootstrapTest(t)
	suffix := uniqueSuffix()
	always := createTestAttribute(t, ctx, "TAlw"+suffix, "always", map[string]float64{"A1": 0})
	never := createTestAttribute(t, ctx, "TNev"+suffix, "never", map[string]float64{"N1": 0})
	tmplID := createTestTemplate(t, ctx, "TNever"+suffix, 100, map[int][]string{always: {"A1"}, never: {"N1"}})
	if _, _, err := services.GenerateVariants(ctx, tmplID); err != nil {
		t.Fatalf("GenerateVariants: %v", err)
	}
	all := [][]interface{}{{"product_tmpl_id", "=", tmplID}}
	before := searchCount(t, ctx, "product.product", all)

	wizardID, err := services.OpenConfigurator(ctx, tmplID)
	if err != nil {
		t.Fatalf("OpenConfigurator: %v", err)
	}
	t.Cleanup(func() { wizardCleanup(t, wizardID) })
	setLineValue(t, ctx, wizardID, always, findPav(t, ctx, always, "A1"))
	setLineValue(t, ctx, wizardID, never, findPav(t, ctx, never, "N1"))

	if _, err := services.ApplyConfigurator(ctx, wizardID); err != nil {
		t.Errorf("ApplyConfigurator: %v", err)
	}
	if after := searchCount(t, ctx, "product.product", all); after != before {
		t.Errorf("apply must not create variants: %d -> %d", before, after)
	}
}

// TestManualArchiveIsKept: neither regeneration nor the configurator may bring
// back a variant the user archived.
func TestManualArchiveIsKept(t *testing.T) {
	ctx := bootstrapTest(t)
	suffix := uniqueSuffix()
	attr := createTestAttribute(t, ctx, "TArc"+suffix, "always", map[string]float64{"X": 0, "Y": 0})
	tmplID := createTestTemplate(t, ctx, "TArchive"+suffix, 100, map[int][]string{attr: {"X", "Y"}})
	if _, _, err := services.GenerateVariants(ctx, tmplID); err != nil {
		t.Fatalf("GenerateVariants: %v", err)
	}
	variant, err := orm.SearchOne(ctx, "product.product",
		map[string]interface{}{"name": "TArchive" + suffix + " (X)"})
	if err != nil || variant == nil {
		t.Fatalf("variant X missing: %v", err)
	}
	id, _ := orm.CoerceInt64(variant["id"])
	if err := orm.UpdateRecordByID(ctx, "product.product", int(id),
		map[string]interface{}{"active": false}); err != nil {
		t.Fatalf("archive: %v", err)
	}
	assertArchived := func(step string) {
		t.Helper()
		row, err := orm.SearchOne(ctx, "product.product", map[string]interface{}{"id": int(id)})
		if err != nil || row == nil || orm.AsBool(row["active"]) {
			t.Errorf("after %s the variant must stay archived", step)
		}
	}

	if _, _, err := services.GenerateVariants(ctx, tmplID); err != nil {
		t.Fatalf("regenerate: %v", err)
	}
	assertArchived("regeneration")

	wizardID, err := services.OpenConfigurator(ctx, tmplID)
	if err != nil {
		t.Fatalf("OpenConfigurator: %v", err)
	}
	t.Cleanup(func() { wizardCleanup(t, wizardID) })
	setLineValue(t, ctx, wizardID, attr, findPav(t, ctx, attr, "X"))
	if _, err := services.ApplyConfigurator(ctx, wizardID); err == nil {
		t.Error("configuring an archived variant must fail")
	}
	assertArchived("configurator")
}
