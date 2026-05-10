package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"github.com/mymmrac/telego"
)

func main() {
	// Cargar variables desde .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal()
	}

	// --- CARGAR VARIABLES DE ENTORNO ---
	appID := os.Getenv("TMB_APP_ID")
	appKey := os.Getenv("TMB_APP_KEY")
	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	chatIDStr := os.Getenv("TELEGRAM_CHAT_ID")

	// Validar que las variables estén configuradas
	if appID == "" || appKey == "" || botToken == "" || chatIDStr == "" {
		fmt.Println("ERROR: Falta configurar las variables de entorno.")
		fmt.Println("Copia el archivo .env.example a .env y completa tus credenciales.")
		os.Exit(1)
	}

	// Convertir chatID a int64
	miChatID, err := strconv.ParseInt(chatIDStr, 10, 64)
	if err != nil {
		fmt.Println("ERROR: TELEGRAM_CHAT_ID inválido (debe ser un número)")
		os.Exit(1)
	}

	bot, _ := telego.NewBot(botToken)

	fmt.Println("Monitor de Seguridad BCN activado...")
	fmt.Println("El sistema revisará incidencias cada 10 minutos.")

	// BUCLE INFINITO
	for {
		// 1. Consultar Incidencias Reales
		url := fmt.Sprintf("https://api.tmb.cat/v1/ibus/incidencies?app_id=%s&app_key=%s", appID, appKey)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Get(url)

		if err != nil {
			fmt.Printf("Error de red: %v. Reintentando en el próximo ciclo...\n", err)
		} else {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()

			var result map[string]any
			json.Unmarshal(body, &result)

			// 2. Analizar si hay incidencias
			if features, ok := result["features"].([]any); ok && len(features) > 0 {
				fmt.Printf("Se han detectado %d incidencias. Avisando a Telegram...\n", len(features))

				for _, f := range features {
					props := f.(map[string]any)["properties"].(map[string]any)
					tipo := props["TIPO_INCIDENCIA"].(string)
					desc := props["DESCRIPCIO_INCIDENCIA"].(string)

					mensaje := fmt.Sprintf("ALERTA DE SEGURIDAD/TRÁFICO*\n\n*Tipo:* %s\n*Detalle:* %s", tipo, desc)

					bot.SendMessage(context.Background(), &telego.SendMessageParams{
						ChatID:    telego.ChatID{ID: miChatID},
						Text:      mensaje,
						ParseMode: telego.ModeMarkdown,
					})
				}
			} else {
				fmt.Printf("✅ [%s] Todo tranquilo en Barcelona.\n", time.Now().Format("15:04"))
			}
		}

		// 3. Dormir 10 minutos para no saturar la API
		time.Sleep(10 * time.Minute)
	}
}
