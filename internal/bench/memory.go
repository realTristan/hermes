package bench

import (
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"time"
)

const (
	// heapMetric is the size of all the objects in the heap, including the ones that weren't collected yet.
	heapMetric string = "/memory/classes/heap/objects:bytes"

	// sampleInterval is how often the heap is measured while looking for its peak.
	sampleInterval time.Duration = 200 * time.Microsecond
)

// Memory is an amount of memory that is in use.
type Memory struct {
	Bytes   int64
	Objects int64
}

// Sub returns the difference between two measurements.
func (m Memory) Sub(other Memory) Memory {
	return Memory{
		Bytes:   m.Bytes - other.Bytes,
		Objects: m.Objects - other.Objects,
	}
}

// ReadMemory collects the garbage, and returns the memory that is still in use.
func ReadMemory() Memory {
	// The second collection frees the objects that are in a sync.Pool
	runtime.GC()
	runtime.GC()

	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)

	return Memory{
		Bytes:   int64(stats.HeapAlloc),
		Objects: int64(stats.HeapObjects),
	}
}

// Retained returns the result of a function, and the memory that it keeps in use.
func Retained[T any](load func() T) (T, Memory) {
	var (
		before Memory = ReadMemory()
		result T      = load()
		after  Memory = ReadMemory()
	)

	return result, after.Sub(before)
}

// Peak returns how much the heap grew by, at most, while a function was running.
func Peak(f func()) int64 {
	// Start from a clean heap, so that the garbage from something else isn't included
	debug.FreeOSMemory()

	var (
		start   int64         = readHeap()
		done    chan struct{} = make(chan struct{})
		highest chan int64    = make(chan int64)
	)

	go func() {
		highest <- watchHeap(done)
	}()

	f()
	close(done)

	return <-highest - start
}

// watchHeap measures the heap until the channel is closed, and returns the highest value.
func watchHeap(done <-chan struct{}) int64 {
	var (
		ticker  *time.Ticker = time.NewTicker(sampleInterval)
		highest int64        = readHeap()
	)

	defer ticker.Stop()

	for {
		select {
		case <-done:
			return max(highest, readHeap())
		case <-ticker.C:
			highest = max(highest, readHeap())
		}
	}
}

// readHeap returns the current size of the heap.
func readHeap() int64 {
	var samples []metrics.Sample = []metrics.Sample{{Name: heapMetric}}
	metrics.Read(samples)

	return int64(samples[0].Value.Uint64())
}
