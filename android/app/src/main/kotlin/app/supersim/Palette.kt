package app.supersim

import android.content.Context
import android.content.res.Configuration

/** The PC app's colors (frontend/src/style.css), dark and light. */
class Palette(val dark: Boolean) {
    private fun c(d: Long, l: Long) = (if (dark) d else l).toInt()
    val surface = c(0xFF1F2221, 0xFFFFFFFF)
    val raised = c(0xFF2A2E2C, 0xFFE9EBEA)
    val line = c(0xFF343937, 0xFFDADEDB)
    val lineHi = c(0xFF7B8580, 0xFF7E8782)
    val text = c(0xFFECEEED, 0xFF1B1E1C)
    val muted = c(0xFFA9B1AD, 0xFF56605A)
    val accent = c(0xFF4FBF8B, 0xFF1C7A50)
    val onAccent = c(0xFF0A2217, 0xFFFFFFFF)
    val red = c(0xFFF08A80, 0xFFB3261E)

    companion object {
        private fun prefs(ctx: Context) = ctx.getSharedPreferences("ui", Context.MODE_PRIVATE)

        /** The user's choice, or the phone's own theme until there is one. */
        fun load(ctx: Context): Palette = Palette(when (prefs(ctx).getString("theme", null)) {
            "dark" -> true
            "light" -> false
            else -> ctx.resources.configuration.uiMode and Configuration.UI_MODE_NIGHT_MASK == Configuration.UI_MODE_NIGHT_YES
        })

        fun save(ctx: Context, dark: Boolean) =
            prefs(ctx).edit().putString("theme", if (dark) "dark" else "light").apply()
    }
}
