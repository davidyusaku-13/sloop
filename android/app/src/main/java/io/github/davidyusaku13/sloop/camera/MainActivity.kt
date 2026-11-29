package io.github.davidyusaku13.sloop.camera

import android.Manifest
import android.app.Activity
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import android.widget.Button
import android.widget.TextView

class MainActivity : Activity() {
    private lateinit var state: TextView
    private lateinit var url: TextView
    private lateinit var detail: TextView
    private lateinit var button: Button

    private val render: (Status.State) -> Unit = { s ->
        state.text = when {
            s.running && s.viewers > 0 -> resources.getQuantityString(R.plurals.viewers, s.viewers, s.viewers)
            s.running -> getString(R.string.waiting)
            s.error != null -> getString(R.string.stopped_error, s.error)
            else -> getString(R.string.stopped)
        }
        url.text = if (s.running) s.url else ""
        detail.text = if (s.running) s.detail else getString(R.string.hint)
        button.text = getString(if (s.running) R.string.stop else R.string.start)
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_main)
        state = findViewById(R.id.state)
        url = findViewById(R.id.url)
        detail = findViewById(R.id.detail)
        button = findViewById(R.id.button)
        button.setOnClickListener {
            if (Status.state.running) {
                startService(Intent(this, CameraService::class.java).setAction(CameraService.ACTION_STOP))
            } else {
                startWithPermissions()
            }
        }
    }

    override fun onStart() {
        super.onStart()
        Status.listen(render)
    }

    override fun onStop() {
        Status.unlisten(render)
        super.onStop()
    }

    private fun startWithPermissions() {
        val needed = buildList {
            add(Manifest.permission.CAMERA)
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) add(Manifest.permission.POST_NOTIFICATIONS)
        }.filter { checkSelfPermission(it) != PackageManager.PERMISSION_GRANTED }
        if (needed.isEmpty()) {
            startForegroundService(Intent(this, CameraService::class.java))
        } else {
            requestPermissions(needed.toTypedArray(), REQUEST_PERMISSIONS)
        }
    }

    override fun onRequestPermissionsResult(requestCode: Int, permissions: Array<out String>, results: IntArray) {
        if (requestCode != REQUEST_PERMISSIONS) return
        if (checkSelfPermission(Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) {
            startForegroundService(Intent(this, CameraService::class.java))
        } else {
            Status.update { it.copy(error = getString(R.string.need_camera)) }
        }
    }

    companion object {
        private const val REQUEST_PERMISSIONS = 1
    }
}
