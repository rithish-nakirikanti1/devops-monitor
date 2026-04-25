package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/mem"
)

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}

func CPUUsage(w http.ResponseWriter, r *http.Request) {
	percent, _ := cpu.Percent(0, false)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"cpu_usage": percent[0],
	})
}

func MemoryUsage(w http.ResponseWriter, r *http.Request) {
	vmStat, _ := mem.VirtualMemory()

	json.NewEncoder(w).Encode(map[string]interface{}{
		"total": vmStat.Total,
		"used":  vmStat.Used,
		"usage": vmStat.UsedPercent,
	})
}