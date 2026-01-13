package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

func main() {

	exePath, _ := os.Executable()
	baseDir := filepath.Dir(exePath)


	pgBin := filepath.Join(baseDir, "engine", "pgsql", "bin", "postgres.exe")
	pgData := filepath.Join(baseDir, "data", "db")
	minioBin := filepath.Join(baseDir, "engine", "minio.exe")
	minioData := filepath.Join(baseDir, "data", "s3")
	appBin := filepath.Join(baseDir, "engine", "mi-app.exe")

	if _, err := os.Stat(filepath.Join(pgData, "PG_VERSION")); os.IsNotExist(err) {
		fmt.Println("Primera ejecución: Inicializando base de datos...")
		initdb := exec.Command(filepath.Join(baseDir, "engine", "pgsql", "bin", "initdb.exe"), 
			"-D", pgData, "-U", "admin")
		hideWindow(initdb)
		initdb.Run()
	}


	pgCmd := exec.Command(pgBin, "-D", pgData, "-p", "5432")
	
	
	minioCmd := exec.Command(minioBin, "server", minioData, "--address", ":9000", "--console-address", ":9001")
	

	appCmd := exec.Command(appBin)

	appCmd.Env = append(os.Environ(),
		"DATABASE_URL=postgresql://admin@127.0.0.1:5432/postgres",
		"PORT=3000",
		"HOSTNAME=0.0.0.0", 
	)

	
	processes := []*exec.Cmd{pgCmd, minioCmd, appCmd}
	for _, cmd := range processes {
		hideWindow(cmd)
		err := cmd.Start()
		if err != nil {
			fmt.Printf("Error al iniciar proceso: %v\n", err)
		}
	}

	
	time.Sleep(3 * time.Second) 
	openBrowser("http://localhost:3000")

	fmt.Println("Servidor activo en http://localhost:3000")
	fmt.Println("Presiona cerrar para detener los servicios.")


	waitExit(processes)
}

func hideWindow(cmd *exec.Cmd) {
	if runtime.GOOS == "windows" {
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	}
}


func openBrowser(url string) {
	var err error
	switch runtime.GOOS {
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	}
	if err != nil {
		fmt.Println("No se pudo abrir el navegador automáticamente.")
	}
}

f
	select {} 
}