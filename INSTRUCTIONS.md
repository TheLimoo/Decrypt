# Setting up Limoo Decrypter Bot on Vercel

### 1. Create a Telegram Bot
*   Message [@BotFather](https://t.me/botfather) on Telegram.
*   Create a new bot and get your **API Token**.

### 2. Deploy to Vercel
*   Push this code to a GitHub repository.
*   Import the repository into [Vercel](https://vercel.com).
*   Add an Environment Variable:
    *   `TELEGRAM_BOT_TOKEN`: Your bot's API Token.
*   Deploy the project.

### 3. Set the Webhook Manually
After deployment, you will get a Vercel URL (e.g., `https://your-project.vercel.app`).

You need to tell Telegram to send updates to your Vercel function. Open your browser or use `curl` to visit the following URL:

`https://api.telegram.org/bot<YOUR_BOT_TOKEN>/setWebhook?url=https://<YOUR_VERCEL_URL>/api`

Replace `<YOUR_BOT_TOKEN>` with your bot token and `<YOUR_VERCEL_URL>` with your Vercel deployment URL.

**Note:** The URL must end with `/api` because the Go function is located in the `api/` directory.

### 4. Verify
*   Go to your bot on Telegram and type `/start`.
*   You should see the home menu with buttons.
*   Upload a `.slip`, `.nm`, `.hat`, `.happ`, or `.npvt` file to decrypt it!
