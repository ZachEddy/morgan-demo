package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `
			<!DOCTYPE html>
			<html>
			<head>
				<title>Hello</title>
				<style>
					body {
						font-family: Arial, sans-serif;
						background-color: #f0f0f0;
						display: flex;
						justify-content: center;
						align-items: center;
						height: 100vh;
					}
					h1 {
						color: #333;
						padding: 20px;
						background: #fff;
						border-radius: 8px;
						box-shadow: 0 0 10px rgba(0,0,0,0.1);
					}
				</style>
			</head>
			<body>
				<h1>Hello Morgan!</h1>
			</body>
			</html>
		`)
	})

	fmt.Println("Server running on http://0.0.0.0:8080")
	if err := http.ListenAndServe("0.0.0.0:8080", nil); err != nil {
		panic(err)
	}
}
