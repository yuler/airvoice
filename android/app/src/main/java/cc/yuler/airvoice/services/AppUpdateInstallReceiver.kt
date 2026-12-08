package cc.yuler.airvoice.services

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent

class AppUpdateInstallReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent?) {
        if (intent == null) return
        AppUpdateInstaller.handleInstallBroadcast(context, intent)
    }
}
