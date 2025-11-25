package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "log"
    "net/http"
)

type StatsResponse struct {
    Sum    int     `json:"sum"`
    Mean   float64 `json:"mean"`
    Min    int     `json:"min"`
    Max    int     `json:"max"`
    StdDev float64 `json:"stddev"`
}

type MatrixRequest struct {
    Matrix [][]int `json:"matrix"`
}

func rotate90(matrix [][]int) [][]int {
    m := len(matrix)
    n := len(matrix[0])
    rotated := make([][]int, n)
    for i := range rotated {
        rotated[i] = make([]int, m)
    }
    for i := 0; i < m; i++ {
        for j := 0; j < n; j++ {
            rotated[j][m-1-i] = matrix[i][j]
        }
    }
    return rotated
}

func handler(w http.ResponseWriter, r *http.Request) {
    var req MatrixRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    rotated := rotate90(req.Matrix)

    // Enviar a Node.js
    payload, _ := json.Marshal(MatrixRequest{Matrix: rotated})
    resp, err := http.Post("http://localhost:3000/stats", "application/json", bytes.NewBuffer(payload))
    if err != nil {
        http.Error(w, "Error enviando a Node API: "+err.Error(), http.StatusInternalServerError)
        return
    }
    defer resp.Body.Close()

    // Leer todo el cuerpo con io.ReadAll
    bodyBytes, err := io.ReadAll(resp.Body)
    if err != nil {
        http.Error(w, "Error leyendo respuesta de Node API: "+err.Error(), http.StatusInternalServerError)
        return
    }

    fmt.Println("Respuesta cruda de Node.js:", string(bodyBytes))

    // Decodificar en la estructura correcta
    var stats StatsResponse
    if err := json.Unmarshal(bodyBytes, &stats); err != nil {
        http.Error(w, "Error decodificando JSON de Node API: "+err.Error(), http.StatusInternalServerError)
        return
    }

    // Reenviar respuesta al cliente
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(stats)
}


func main() {
    http.HandleFunc("/rotate", handler)
    log.Println("Go API escuchando en :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
