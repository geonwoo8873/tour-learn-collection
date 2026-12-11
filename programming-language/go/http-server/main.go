package main

import (
	"http-server/api"
	"net/http"
)

func DefaultRouter() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"api":"default","status":"success","message":"Hello, World!"}`))
	})
}

func main() {

	DefaultRouter()
	// 사용자 API 라우팅 설정으로 요청에 대한 결과를 확인하고 싶은 경우 [curl -X POST http://localhost:8080/api/v1/users/1]
	http.HandleFunc("POST /api/v1/users/{id}", api.UserAPI)

	// HTTP 서버의 시작과 함께 8080 포트를 리스닝한다.
	// ListenAndServe 함수는 지정된 포트에서 HTTP 요청을 수신하고 처리한다. [단 서버 시작에 실패하면 에러를 반환한다.]
	http.ListenAndServe(":8080", nil)
}
