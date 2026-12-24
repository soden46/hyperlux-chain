package main

import (
	"log"
	"os"
	"runtime/pprof"

	"github.com/soden46/hyperlux-chain/cli"
)

func main() {
	exitCode := 0

	// os.Exit sebagai tindakan terakhir (defer pertama didaftar = jalankan terakhir)
	// sehingga semua defer pprof di bawahnya tetap berjalan sebelum proses keluar.
	defer func() {
		if exitCode != 0 {
			os.Exit(exitCode)
		}
	}()

	// ---------------------- Profiling CPU ----------------------
	cpuProfileFile, err := os.Create("cpu.prof")
	if err != nil {
		log.Fatal("Tidak bisa membuat file CPU profile: ", err)
	}
	defer cpuProfileFile.Close()

	if err := pprof.StartCPUProfile(cpuProfileFile); err != nil {
		log.Fatal("Tidak bisa memulai CPU profile: ", err)
	}
	defer pprof.StopCPUProfile()

	// ---------------------- Jalankan Program Utama ----------------------
	exitCode = cli.RunCLI()

	// ---------------------- Profiling Memori ----------------------
	memProfileFile, err := os.Create("mem.prof")
	if err != nil {
		log.Fatal("Tidak bisa membuat file memory profile: ", err)
	}
	defer memProfileFile.Close()

	if err := pprof.WriteHeapProfile(memProfileFile); err != nil {
		log.Fatal("Tidak bisa menulis heap profile: ", err)
	}
}