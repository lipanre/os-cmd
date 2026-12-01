package route

import "net/http"

func init() {
	http.HandleFunc("/heartbeat", heartbeat)
}

func heartbeat(w http.ResponseWriter, req *http.Request) {
	_, err := w.Write([]byte("heartbeat"))
	if err != nil {
		return
	}
}
