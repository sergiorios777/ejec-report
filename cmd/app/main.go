package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"ejec-report/internal/db"
	"ejec-report/internal/server"
)

// abrirNavegador intenta abrir la URL en el navegador predeterminado del sistema
func abrirNavegador(url string) {
	time.Sleep(300 * time.Millisecond)

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		// Intento 1: rundll32
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
		if err := cmd.Start(); err != nil {
			// Intento 2 (fallback): cmd /c start
			cmd = exec.Command("cmd", "/c", "start", url)
			_ = cmd.Start()
		}
		return
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	}

	if cmd != nil {
		_ = cmd.Start()
	}
}

func main() {
	portFlag := flag.Int("port", 0, "Puerto específico para el servidor web (0 para automático)")
	noBrowser := flag.Bool("no-browser", false, "No abrir el navegador automáticamente")
	dbPath := flag.String("db", "siaf_datos.db", "Ruta del archivo de base de datos SQLite")
	flag.Parse()

	// Conectar a SQLite (crea el archivo y la estructura si no existen)
	database, err := db.Conectar(*dbPath)
	if err != nil {
		log.Fatalf("Error conectando con la base de datos SQLite (%s): %v", *dbPath, err)
	}
	defer database.Close()
	repo := db.NewRepository(database)

	// Asignar listener exclusivamente en 127.0.0.1 para máxima seguridad y evitar alertas de firewall
	addr := fmt.Sprintf("127.0.0.1:%d", *portFlag)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Error al enlazar el puerto local (%s): %v", addr, err)
	}

	port := listener.Addr().(*net.TCPAddr).Port
	appURL := fmt.Sprintf("http://127.0.0.1:%d", port)

	shutdownChan := make(chan struct{}, 1)
	srvInstance, err := server.NewServer(repo, shutdownChan)
	if err != nil {
		log.Fatalf("Error inicializando componentes: %v", err)
	}

	mux := http.NewServeMux()
	if err := srvInstance.RegistrarRutas(mux); err != nil {
		log.Fatalf("Error registrando rutas HTTP: %v", err)
	}

	httpServer := &http.Server{
		Handler:      mux,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	// Manejo de señales de terminación del SO (Ctrl+C, SIGTERM)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	fmt.Println("==================================================================")
	fmt.Println("   SIAF - Analizador de Ejecución Presupuestaria (Formato A)")
	fmt.Printf("   Base de datos SQLite: %s\n", *dbPath)
	fmt.Printf("   Servidor iniciado en: %s\n", appURL)
	if !*noBrowser {
		fmt.Println("   Abriendo navegador web automáticamente...")
	}
	fmt.Println("   Para salir: presiona Ctrl+C o el botón 'Cerrar' en la interfaz")
	fmt.Println("==================================================================")

	if !*noBrowser {
		go abrirNavegador(appURL)
	}

	// Rutina de servidor en segundo plano
	go func() {
		if err := httpServer.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Error en el servidor HTTP: %v", err)
		}
	}()

	// Esperar señal de cierre del usuario o de la interfaz web
	select {
	case <-sigChan:
		fmt.Println("\nSeñal de interrupción recibida...")
	case <-shutdownChan:
		fmt.Println("\nCierre solicitado desde la interfaz web...")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("Aviso durante el apagado: %v", err)
	}
	fmt.Println("Aplicación detenida correctamente.")
}
