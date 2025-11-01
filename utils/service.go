package utils

import(
	"go-two/models"
	"encoding/json"
	"os"
	"log"
	"github.com/joho/godotenv"
	supabase "github.com/supabase-community/supabase-go"
	"github.com/gin-gonic/gin"
	"net/http"
)


func GetData(c *gin.Context){
	client:= initializeSupabaseClient()

	data, count, err := client.From("Table1").Select("*", "exact", false).Execute()
	
	var result []models.User
	err = json.Unmarshal(data, &result)
	if err != nil {
		log.Fatalf("Error fetching users: %v", err)
	}

	log.Println(count)

	c.JSON(200, result)
}


func SetData(c *gin.Context){
	client:= initializeSupabaseClient()
	var payload models.User
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, count, err := client.From("Table1").Insert(payload, false, "", "", "").Execute()

	if err != nil {
		log.Printf("Error inserting data: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to insert data"})
		return
	}

	log.Printf("Inserted %d rows", count)
	log.Printf("Response data: %s", data)
	c.JSON(http.StatusOK, gin.H{"message": "Data inserted successfully"})

}

func initializeSupabaseClient()(*supabase.Client){
	apiKey, apiUrl := loadEnv()
	client,err := supabase.NewClient(apiUrl, apiKey, nil)
	if err!=nil{
		log.Fatalln("Failed to connect to supabase",err)
	}
	return client
}

 func loadEnv()(string, string){
	
	err:=godotenv.Load()

	if err !=nil{
		log.Fatalln("Error loading the env",err)
	}

	apiKey:=os.Getenv("API_KEY")
	apiUrl:=os.Getenv("API_URL")

	return apiKey,apiUrl
 }