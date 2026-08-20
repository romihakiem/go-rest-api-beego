package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/beego/beego/v2/server/web"

	"go-rest-api-beego/config"
	"go-rest-api-beego/routers"
)

func main() {
	// Koneksi database + auto migrate
	config.ConnectDB()

	// Daftarkan semua route (disimpan Beego di web.BeeApp.Handlers)
	routers.Init()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	// web.BeeApp.Handlers adalah *web.ControllerRegister milik Beego, yang
	// mengimplementasikan http.Handler (method ServeHTTP). Dengan
	// membungkusnya sendiri di http.Server{} -- bukan memanggil web.Run()
	// langsung -- kita dapat kontrol penuh untuk graceful shutdown yang
	// konsisten dengan skeleton lain (native, httprouter, Gorilla Mux, Gin).
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      web.BeeApp.Handlers,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Jalankan server di goroutine terpisah supaya tidak blocking
	go func() {
		log.Printf("Server berjalan di port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server gagal dijalankan: %v", err)
		}
	}()

	// ==== Graceful shutdown ====
	// Tunggu sinyal interrupt (Ctrl+C) atau terminate (dari orchestrator/systemd)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Sinyal shutdown diterima, mematikan server...")

	// Beri waktu maksimal 10 detik untuk request yang sedang berjalan selesai
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server dipaksa shutdown: %v", err)
	}

	// Tutup koneksi database
	if sqlDB, err := config.DB.DB(); err == nil {
		sqlDB.Close()
	}

	log.Println("Server berhasil dimatikan dengan graceful")
}
