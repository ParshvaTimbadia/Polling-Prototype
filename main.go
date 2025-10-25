package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func main() {
	// --- env from docker-compose ---
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "3306")
	name := getEnv("DB_NAME", "polling_demo")
	user := getEnv("DB_USER", "appuser")
	pass := getEnv("DB_PASS", "apppw")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		user, pass, host, port, name)

	// connect with retry (because MySQL may need a few seconds)
	var err error
	for i := 0; i < 30; i++ {
		DB, err = sql.Open("mysql", dsn)
		if err == nil {
			if pingErr := DB.Ping(); pingErr == nil {
				break
			} else {
				err = pingErr
			}
		}
		log.Println("DB not ready yet, retrying...", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatal("could not connect to db:", err)
	}

	// create table if not exists
	if err := initSchema(); err != nil {
		log.Fatal("failed to init schema:", err)
	}

	r := gin.Default()

	// start async job: POST /servers/:server_id
	r.POST("/servers/:server_id", func(ctx *gin.Context) {
		serverID := ctx.Param("server_id")
		go createEC2(serverID)
		ctx.JSON(200, gin.H{"submitted": "ok"})
	})

	// short poll: GET /short/status/:server_id
	r.GET("/short/status/:server_id", func(ctx *gin.Context) {
		serverID := ctx.Param("server_id")
		status, err := getStatus(serverID)
		if err != nil {
			ctx.JSON(500, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(200, gin.H{"status": status})
	})

	// long poll: GET /long/status/:server_id?currentStatus=SOMETHING
	r.GET("/long/status/:server_id", func(ctx *gin.Context) {
		serverID := ctx.Param("server_id")
		lastStatus := ctx.Query("currentStatus")

		status, changed, err := waitForStatusChange(ctx, serverID, lastStatus, 30*time.Second)
		if err != nil {
			ctx.JSON(500, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(200, gin.H{
			"changed": changed,
			"status":  status,
		})
	})

	// debug: GET /status/:server_id
	r.GET("/status/:server_id", func(ctx *gin.Context) {
		serverID := ctx.Param("server_id")
		status, err := getStatus(serverID)
		if err != nil {
			ctx.JSON(500, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(200, gin.H{
			"server_id": serverID,
			"status":    status,
		})
	})

	log.Println("listening on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

func getEnv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}

// ---------- DB bootstrap ----------

func initSchema() error {
	_, err := DB.Exec(`
        CREATE TABLE IF NOT EXISTS p_servers (
            server_id INT PRIMARY KEY,
            status    VARCHAR(50) NOT NULL
        );
    `)
	return err
}

// ---------- DB helpers ----------

func getStatus(serverID string) (string, error) {
	var status string
	row := DB.QueryRow(`SELECT status FROM p_servers WHERE server_id = ?;`, serverID)
	if err := row.Scan(&status); err != nil {
		return "", err
	}
	return status, nil
}

func setStatus(serverID string, newStatus string) error {
	_, err := DB.Exec(`UPDATE p_servers SET status = ? WHERE server_id = ?;`,
		newStatus, serverID)
	return err
}

func createOrUpdateStatus(serverID string, status string) error {
	_, err := DB.Exec(`
        INSERT INTO p_servers (server_id, status) 
        VALUES (?, ?) 
        ON DUPLICATE KEY UPDATE status = VALUES(status);
    `, serverID, status)
	return err
}

// ---------- async job simulation ----------

func createEC2(serverID string) {
	log.Println("creating server", serverID)

	// Create row with REQUESTED status if it doesn't exist
	if err := createOrUpdateStatus(serverID, "REQUESTED"); err != nil {
		log.Println("create/update error:", err)
		return
	}
	log.Println("status -> REQUESTED")

	time.Sleep(2 * time.Second)

	if err := setStatus(serverID, "TODO"); err != nil {
		log.Println("update error:", err)
		return
	}
	log.Println("status -> TODO")

	time.Sleep(5 * time.Second)

	if err := setStatus(serverID, "IN_PROGRESS"); err != nil {
		log.Println("update error:", err)
		return
	}
	log.Println("status -> IN_PROGRESS")

	time.Sleep(5 * time.Second)

	if err := setStatus(serverID, "DONE"); err != nil {
		log.Println("update error:", err)
		return
	}
	log.Println("status -> DONE (complete)")
}

// ---------- long poll logic ----------

func waitForStatusChange(
	ctx context.Context,
	serverID string,
	lastStatus string,
	timeout time.Duration,
) (status string, changed bool, err error) {

	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	for {
		select {
		case <-waitCtx.Done():
			current, e := getStatus(serverID)
			return current, false, e

		default:
			current, e := getStatus(serverID)
			if e != nil {
				return "", false, e
			}

			if current != lastStatus {
				return current, true, nil
			}

			time.Sleep(1 * time.Second)
		}
	}
}
