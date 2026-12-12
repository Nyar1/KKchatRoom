package chat

import "net/http"

func GetMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "web/index.html")
	})
	mux.HandleFunc("/hello", hello)
	mux.HandleFunc("/wjsm", wjsm)
	mux.HandleFunc("/handleConnection", func(writer http.ResponseWriter, request *http.Request) {
		HandleConnection(writer, request)
	})

	return mux
}
