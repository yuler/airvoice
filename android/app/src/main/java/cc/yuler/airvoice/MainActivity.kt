package cc.yuler.airvoice

import android.content.Intent
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.viewModels
import cc.yuler.airvoice.ui.screens.MainScreen
import cc.yuler.airvoice.ui.viewmodel.AirvoiceViewModel

class MainActivity : ComponentActivity() {
    private val viewModel: AirvoiceViewModel by viewModels()

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        if (savedInstanceState == null) {
            handleDeepLinkIntent(intent)
        }
        setContent {
            MainScreen(viewModel = viewModel)
        }
    }

    override fun onResume() {
        super.onResume()
        viewModel.setAppInForeground(true)
    }

    override fun onPause() {
        viewModel.setAppInForeground(false)
        super.onPause()
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        handleDeepLinkIntent(intent)
    }

    private fun handleDeepLinkIntent(intent: Intent?) {
        if (intent?.action != Intent.ACTION_VIEW) return
        val uri = intent.data ?: return
        if (!uri.scheme.equals("airvoice", ignoreCase = true)) return
        viewModel.handlePairingInput(uri.toString())
    }
}
