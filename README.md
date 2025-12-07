WarehouseControl

🚀 Установка и запуск
 
 Запустите проект:

    1) make dockerRun - ВСЕ УСТАНОВИТСЯ

🧪 Тестирование

Чтобы затестировать код и узнать покрытие введите команду:

    make testAll

💻 Технический стек

    Язык программирования: Go 1.25
    Web-фреймворк: Ginext
    База данных: PostgreSQL
    Миграции: Migrate
    Логгирование: zerolog
    Документация API: Swagger
    Кэш: Redis 
    Контейнеризация: Docker, Docker Compose

HTTP API
	
	r.GET("/", rend.RootRedirect)
	r.GET("/home", jwt.ValidateTokenMiddleware(manager), rend.Home)

	r.GET("/login", rend.Loginpage)
	r.GET("/register", rend.Registerpage)
	r.POST("/user/register", auth.Register)
	r.POST("/user/login", auth.Login)
	r.POST("/user/refresh", auth.RefreshToken)

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, docsURL))

	itemsGroup := r.Group("/items")
	itemsGroup.Use(jwt.ValidateTokenMiddleware(manager))
	itemsGroup.Use(jwt.RequireRole(jwt.Admin, jwt.Manager))
	{
		itemsGroup.POST("/create", items.CreateItemHandler)
		itemsGroup.GET("/getall", items.GetItemsHandler)
		itemsGroup.GET("/history/:id", items.GetItemHistoryHandler)
		itemsGroup.PUT("/update/:id", items.UpdateItemHandler)
		itemsGroup.DELETE("/delete/:id", items.DeleteItemHandler)
	}

	viewerGroup := r.Group("/viewer")
	viewerGroup.Use(jwt.ValidateTokenMiddleware(manager))
	viewerGroup.Use(jwt.RequireRole(jwt.Viewer))

	profileGroup := r.Group("/profile")
	profileGroup.Use(jwt.ValidateTokenMiddleware(manager))
	{
		profileGroup.GET("/", items.GetUserProfileHandler)
	}
