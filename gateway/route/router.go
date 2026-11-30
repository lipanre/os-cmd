package route

import "net/http"

func init() {
	http.HandleFunc("/hardBeat", hardBeat)
}

func hardBeat(w http.ResponseWriter, req *http.Request) {
	_, err := w.Write([]byte("Hard Beat"))
	if err != nil {
		return
	}
}
