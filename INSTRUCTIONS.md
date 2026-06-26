# Setting up Limoo Decrypter Bot on Vercel

### 1. Create a Telegram Bot
*   Message [@BotFather](https://t.me/botfather) on Telegram.
*   Create a new bot and get your **API Token**.

### 2. Deploy to Vercel
*   Push this code to a GitHub repository.
*   Import the repository into [Vercel](https://vercel.com).
*   **Settings to Change:**
    *   Vercel should automatically detect the Go project.
    *   Ensure the **Environment Variable** `TELEGRAM_BOT_TOKEN` is set before or during deployment.
    *   The project is configured for **Go 1.23**. If you have issues, check that Vercel is using the correct Go runtime.
*   Deploy the project.

### 3. Set the Webhook Manually
After deployment, you will get a Vercel URL (e.g., `https://your-project.vercel.app`).

You need to tell Telegram to send updates to your Vercel function. Open your browser or use `curl` to visit the following URL:

`https://api.telegram.org/bot<YOUR_BOT_TOKEN>/setWebhook?url=https://<YOUR_VERCEL_URL>/api`

Replace `<YOUR_BOT_TOKEN>` with your bot token and `<YOUR_VERCEL_URL>` with your Vercel deployment URL.

**Note:** The URL must end with `/api` because the Go function is located in the `api/` directory.

### 4. Troubleshooting
If the bot doesn't respond:
1. Check the Vercel **Logs** for any error messages.
2. Ensure `TELEGRAM_BOT_TOKEN` is correct.
3. Make sure you visited the `setWebhook` URL and received a `{"ok":true,...}` response.

### 5. Features
*   Go to your bot on Telegram and type `/start`.
*   Upload a `.slip`, `.nm`, `.hat`, `.happ`, or `.npvt` file to decrypt it!
