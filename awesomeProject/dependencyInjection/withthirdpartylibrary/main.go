package main

func main() {
	mysqlService := InitializeMySQLService()
	mysqlService.PerformTask()

	mongoService := InitializeMongoDBService()
	mongoService.PerformTask()
}
