package main
import "sync/atomic"
var recoveryMetrics struct {
 pathMemory,pathDisk,pathMiss,pathNS atomic.Uint64
 providerMemory,providerDisk,providerMiss,providerNS atomic.Uint64
}
func recoveryMetricSnapshot() map[string]uint64 {
 return map[string]uint64{
 "path_memory_hits":recoveryMetrics.pathMemory.Load(),"path_disk_hits":recoveryMetrics.pathDisk.Load(),"path_misses":recoveryMetrics.pathMiss.Load(),"path_ns":recoveryMetrics.pathNS.Load(),
 "provider_memory_hits":recoveryMetrics.providerMemory.Load(),"provider_disk_hits":recoveryMetrics.providerDisk.Load(),"provider_misses":recoveryMetrics.providerMiss.Load(),"provider_ns":recoveryMetrics.providerNS.Load(),
 }
}
