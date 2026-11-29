package io.github.davidyusaku13.sloop.camera

import android.os.Handler
import android.os.Looper
import java.util.concurrent.CopyOnWriteArrayList

/** What the service is doing, for the screen and the notification. */
object Status {
    data class State(
        val running: Boolean = false,
        val url: String? = null,
        val viewers: Int = 0,
        val detail: String = "",
        /** Uptime and restarts, while running. */
        val health: String = "",
        /** A problem the service is recovering from, while running. */
        val problem: String? = null,
        /** Why the service stopped. */
        val error: String? = null,
    )

    @Volatile
    var state = State()
        private set

    private val main = Handler(Looper.getMainLooper())
    private val listeners = CopyOnWriteArrayList<(State) -> Unit>()

    fun update(change: (State) -> State) {
        synchronized(this) { state = change(state) }
        val s = state
        main.post { for (l in listeners) l(s) }
    }

    fun listen(l: (State) -> Unit) {
        listeners.add(l)
        l(state)
    }

    fun unlisten(l: (State) -> Unit) = listeners.remove(l)
}
