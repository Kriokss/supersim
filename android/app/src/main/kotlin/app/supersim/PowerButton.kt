package app.supersim

import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.RectF
import android.graphics.Typeface
import android.os.SystemClock
import android.view.View

/**
 * The big round button, the same as in the PC app: a flat disc with a power
 * sign and a word under it. On: filled green. Busy: an arc goes round it.
 */
class PowerButton(ctx: Context, private val c: Palette) : View(ctx) {

    enum class Look { OFF, BUSY, ON }

    var look = Look.OFF
        set(v) { field = v; invalidate() }

    var label = ""
        set(v) { field = v; contentDescription = v; invalidate() }

    private val d = ctx.resources.displayMetrics.density
    private val fill = Paint(Paint.ANTI_ALIAS_FLAG)
    private val line = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.STROKE; strokeCap = Paint.Cap.ROUND }
    private val word = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        textAlign = Paint.Align.CENTER
        textSize = 17 * ctx.resources.displayMetrics.scaledDensity
        typeface = Typeface.DEFAULT_BOLD
        isFakeBoldText = true // some phones (Xiaomi) swap in a font without a bold weight
    }
    private val box = RectF()

    init {
        isClickable = true
        isFocusable = true
    }

    override fun onMeasure(w: Int, h: Int) {
        val size = (190 * d).toInt()
        setMeasuredDimension(resolveSize(size, w), resolveSize(size, h))
    }

    override fun setPressed(pressed: Boolean) {
        super.setPressed(pressed)
        val s = if (pressed) 0.98f else 1f
        animate().scaleX(s).scaleY(s).setDuration(100).start()
    }

    override fun onDraw(cv: Canvas) {
        val cx = width / 2f
        val cy = height / 2f
        val r = minOf(width, height) / 2f - 10 * d
        val on = look == Look.ON

        fill.color = if (on) c.accent else c.raised
        cv.drawCircle(cx, cy, r, fill)
        if (!on) {
            line.strokeWidth = d
            line.color = c.lineHi
            cv.drawCircle(cx, cy, r, line)
        }
        if (look == Look.BUSY) {
            val moving = ValueAnimator.areAnimatorsEnabled()
            val turn = if (moving) (SystemClock.uptimeMillis() % 1100) / 1100f * 360f else 0f
            line.strokeWidth = 3 * d
            line.color = c.accent
            val ar = r + 6 * d
            box.set(cx - ar, cy - ar, cx + ar, cy + ar)
            cv.drawArc(box, turn - 90f, 90f, false, line)
            if (moving) postInvalidateOnAnimation()
        }

        // power sign, with the word under it
        val ink = if (on) c.onAccent else c.text
        val ir = 20 * d
        val iy = cy - 14 * d
        line.strokeWidth = 4 * d
        line.color = ink
        box.set(cx - ir, iy - ir, cx + ir, iy + ir)
        cv.drawArc(box, -52f, 284f, false, line)
        cv.drawLine(cx, iy - ir - 4 * d, cx, iy - 1 * d, line)
        word.color = ink
        cv.drawText(label, cx, cy + 38 * d, word)
    }
}
