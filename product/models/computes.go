package models

import "sumeru_addons/product/services"

// Compute functions named by the `compute=` tags; zmodels.go binds them.
var (
	combination   = services.ComputeCombination
	price_extra   = services.ComputePriceExtra
	variant_count = services.ComputeVariantCount
)
