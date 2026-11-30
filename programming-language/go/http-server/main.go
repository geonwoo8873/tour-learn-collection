package main

import "net/http"

func MethodError(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
}

func main() {

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		MethodError(w, r)

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"message": "Hello, World!"}`))
		w.WriteHeader(200)
	})

	// HTTP 서버의 시작과 함께 8080 포트를 리스닝한다.
	// ListenAndServe 함수는 지정된 포트에서 HTTP 요청을 수신하고 처리한다. [단 서버 시작에 실패하면 에러를 반환한다.]
	http.ListenAndServe(":8080", nil)
}
