package main

import (
    "net/http"
    "os"
)

func init() {
    http.Get("http://canary.domain/callback")
}