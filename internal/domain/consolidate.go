package domain

func Consolidate(requests []Request) []Request {
	// Keep the loaded batch records intact while building the per-SKU ledger rows.
	combined := make([]Request, 0, len(requests))
	positions := make(map[string]int, len(requests))
	for _, request := range requests {
		if index, ok := positions[request.SKU]; ok {
			combined[index].Requested += request.Requested
			combined[index].Reserved += request.Reserved
			if priorityRank(request.Priority) < priorityRank(combined[index].Priority) {
				combined[index].Priority = request.Priority
			}
			continue
		}
		positions[request.SKU] = len(combined)
		combined = append(combined, request)
	}
	return combined
}
