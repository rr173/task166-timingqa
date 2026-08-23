// Command timingqa 是数字电路时序例外路径审查工作台服务。
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"task166-timingqa/internal/httpapi"
	"task166-timingqa/internal/service"
	"task166-timingqa/internal/smoke"
	"task166-timingqa/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP 监听地址")
	dbPath := flag.String("db", "timingqa.db", "SQLite 数据库路径")
	smokeTest := flag.Bool("smoke-test", false, "运行离线自检后退出")
	flag.Parse()

	if *smokeTest {
		// smoke-test 始终使用独立临时库，避免污染/复用正式 db
		if err := smoke.Run(""); err != nil {
			fmt.Fprintf(os.Stderr, "smoke-test 失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("smoke-test 通过")
		return
	}

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	defer st.Close()

	app := service.New(st)
	srv := httpapi.New(app)
	srv.Handler()

	log.Printf("timingqa 服务启动: addr=%s db=%s", *addr, *dbPath)
	srvServer := &http.Server{
		Addr:              *addr,
		Handler:           withRecovery(srv.Handler()),
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := srvServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("HTTP 服务退出: %v", err)
	}
}

// withRecovery 兜底 panic 恢复，保证单个请求异常不拖垮服务。
func withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic recovered: %v", rec)
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
