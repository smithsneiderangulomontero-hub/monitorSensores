# Monitor de Seguridad BCN

Monitor de incidencias de tráfico en Barcelona con alertas a Telegram.

## 🔒 Configuración Segura (IMPORTANTE)

### Pasos para ejecutar el proyecto:

1. **Clona el repositorio**
   ```bash
   git clone <tu-repo>
   cd monitor_sensores
   ```

2. **Copia el archivo de ejemplo**
   ```bash
   cp .env.example .env
   ```

3. **Edita `.env` con tus credenciales**
   ```bash
   nano .env
   # O con tu editor favorito
   ```
   
   Necesitas:
   - **TMB_APP_ID**: Tu App ID de TMB (https://api.tmb.cat)
   - **TMB_APP_KEY**: Tu App Key de TMB
   - **TELEGRAM_BOT_TOKEN**: Token de tu bot de Telegram (@BotFather)
   - **TELEGRAM_CHAT_ID**: Tu ID de usuario de Telegram (@userinfobot)

4. **Ejecuta el programa**
   ```bash
   go run .
   ```

## ⚠️ Seguridad

- **NUNCA** subes el archivo `.env` a GitHub
- El `.gitignore` protege automáticamente estos archivos
- Los secrets se cargan desde variables de entorno
- Usa `.env.example` como referencia para nuevos usuarios

## En Producción

Para servidor/producción, define las variables de entorno así:

```bash
export TMB_APP_ID="tu_app_id"
export TMB_APP_KEY="tu_app_key"
export TELEGRAM_BOT_TOKEN="tu_bot_token"
export TELEGRAM_CHAT_ID="tu_chat_id"
go run .
```

O con herramientas como Systemd:
```ini
Environment="TMB_APP_ID=value"
Environment="TMB_APP_KEY=value"
...
```
