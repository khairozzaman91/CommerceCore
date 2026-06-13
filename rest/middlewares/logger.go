package middlewares

import (
	"fmt"
	"net/http"
	"time"
)

func Logger(next http.Handler) http.Handler{


	handel := func (w http.ResponseWriter, r *http.Request)  {

		start_time := time.Now()

		fmt.Println("first ami print hobo")
        next.ServeHTTP(w, r)

		fmt.Println("then ami last print hobo")
        fmt.Println(r.URL.Path, r.Method, time.Since(start_time))
		
	}

	return  http.HandlerFunc(handel)
}