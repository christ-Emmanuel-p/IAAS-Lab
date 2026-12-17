port := os.Getenv("PORT")
if port == "" {
    port = "8080" // pour les tests en local
}
log.Fatal(http.ListenAndServe(":"+port, nil))
