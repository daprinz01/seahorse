package pool

import "sync"

type (
	SeahorseJobs interface {
		DoWork(workItem interface{}, id int, wg *sync.WaitGroup)
		CreateJobs(jobCount int) []interface{}
	}
)
