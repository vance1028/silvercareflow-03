package domain

func StatusCounts(care_tasks []CareTask) map[CareTaskStatus]int {
	counts := make(map[CareTaskStatus]int)
	for _, task := range care_tasks {
		counts[task.Status]++
	}
	return counts
}
