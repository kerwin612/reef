package pricing

// CalculateCost computes the total cost in USD for a model invocation given
// token counts and the pricing database.
func CalculateCost(db *Database, model string, inputTokens, outputTokens, cacheReadTokens, cacheWriteTokens int) float64 {
	p := db.Get(model)
	if p == nil {
		return 0
	}
	const perMillion = 1_000_000.0
	cost := float64(inputTokens) * p.Input / perMillion
	cost += float64(outputTokens) * p.Output / perMillion
	cost += float64(cacheReadTokens) * p.CacheRead / perMillion
	cost += float64(cacheWriteTokens) * p.CacheWrite / perMillion
	return cost
}
