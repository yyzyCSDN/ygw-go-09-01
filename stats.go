package permitpool

type Stats struct {
	Active, Done int
	BytesRead    int64
}

func Summarize(values []Transfer) Stats {
	var result Stats
	for _, value := range values {
		if value.Status == StatusActive {
			result.Active++
		} else if value.Status == StatusDone {
			result.Done++
		}
		result.BytesRead += value.BytesRead
	}
	return result
}
