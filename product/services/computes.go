package services

import (
	"context"
	"strings"

	"sumeru/core/orm"
)

// ComputeCombination resolves the variant's attribute values into "Red, M".
func ComputeCombination(ctx context.Context, rec map[string]interface{}) (interface{}, error) {
	key := strings.TrimSpace(orm.AsString(rec["combination_indices"]))
	if key == "" {
		return "", nil
	}
	return combinationName(orm.ContextWithBypass(ctx, true), key), nil
}

// ComputePriceExtra sums the price_extra of the combination's ptavs.
func ComputePriceExtra(ctx context.Context, rec map[string]interface{}) (interface{}, error) {
	key := strings.TrimSpace(orm.AsString(rec["combination_indices"]))
	if key == "" {
		return 0, nil
	}
	return combinationPriceExtra(orm.ContextWithBypass(ctx, true), key), nil
}

// ComputeVariantCount counts the template's active variants.
func ComputeVariantCount(ctx context.Context, rec map[string]interface{}) (interface{}, error) {
	id, ok := orm.CoerceInt64(rec["id"])
	if !ok || id <= 0 {
		return 0, nil
	}
	n, err := orm.SearchCount(orm.ContextWithBypass(ctx, true), "product.product",
		[][]interface{}{{"product_tmpl_id", "=", id}, {"active", "=", true}})
	if err != nil {
		return 0, nil
	}
	return n, nil
}

// ComputeWizardTotal shows the estimated price of the current selection.
func ComputeWizardTotal(ctx context.Context, rec map[string]interface{}) (interface{}, error) {
	id, ok := orm.CoerceInt64(rec["id"])
	if !ok || id <= 0 {
		return 0, nil
	}
	total, err := totalPriceForWizard(orm.ContextWithBypass(ctx, true), int(id))
	if err != nil {
		return 0, nil
	}
	return total, nil
}
