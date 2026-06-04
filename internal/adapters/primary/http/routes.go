package httpadapter

func (a *adapter) setupRoutes() {
	a.router.GET("/hello/:name", HelloHandler)
}
