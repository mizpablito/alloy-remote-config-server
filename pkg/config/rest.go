package config

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func StartRestServer(listenAddr string, port int) {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
	})

	mux.HandleFunc("/templates", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		templateList := make([]string, 0)
		for name := range templates {
			templateList = append(templateList, name)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(templateList)
	})

	mux.HandleFunc("/configs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
	})


	//TO DELETE
	// r.GET("/configs", func(c *gin.Context) {
	// 	configs, err := globalStorage.GetAll()
	// 	if err != nil {
	// 		c.JSON(http.StatusBadRequest, err)
	// 		return
	// 	}
	// 	c.JSON(http.StatusOK, configs)
	// })

	// r.GET("/configs/:id", func(c *gin.Context) {
	// 	id := c.Param("id")
	// 	config, err := globalStorage.Get(id)
	// 	if err != nil {
	// 		c.JSON(http.StatusBadRequest, err)
	// 		return
	// 	}
	// 	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(config))
	// })


	mux.Handle("/metrics", promhttp.Handler())

	addr := fmt.Sprintf("%s:%d", listenAddr, port)
	log.Printf("Start listening (REST) on port %d", port)
	http.ListenAndServe(addr, mux)

}
