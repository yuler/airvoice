package cc.yuler.airvoice.services

import android.content.Context
import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import android.net.NetworkRequest
import android.util.Log

/**
 * Monitors Wi-Fi network restoration via ConnectivityManager.NetworkCallback so
 * ConnectionManager can probe LAN and seamlessly switch back from Relay when idle.
 */
class WifiNetworkMonitor(
    context: Context,
    private val onWifiAvailable: () -> Unit,
    private val onNetworkChanged: (() -> Unit)? = null
) {
    private val connectivityManager =
        context.applicationContext.getSystemService(Context.CONNECTIVITY_SERVICE) as? ConnectivityManager
    private var callback: ConnectivityManager.NetworkCallback? = null

    fun isWifiActive(): Boolean {
        val cm = connectivityManager ?: return false
        return try {
            val active = cm.activeNetwork ?: return false
            cm.getNetworkCapabilities(active)?.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) == true
        } catch (_: Exception) {
            false
        }
    }

    @Synchronized
    fun start() {
        if (callback != null) return
        val cm = connectivityManager ?: return
        val request = NetworkRequest.Builder()
            .addCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
            .build()
        val cb = object : ConnectivityManager.NetworkCallback() {
            override fun onAvailable(network: Network) {
                if (isWifiActive()) {
                    onWifiAvailable()
                }
                onNetworkChanged?.invoke()
            }

            override fun onCapabilitiesChanged(network: Network, networkCapabilities: NetworkCapabilities) {
                if (networkCapabilities.hasTransport(NetworkCapabilities.TRANSPORT_WIFI)) {
                    onWifiAvailable()
                }
            }

            override fun onLost(network: Network) {
                if (isWifiActive()) {
                    onWifiAvailable()
                }
                onNetworkChanged?.invoke()
            }
        }
        try {
            cm.registerNetworkCallback(request, cb)
            callback = cb
        } catch (e: Exception) {
            Log.w("WifiNetworkMonitor", "Failed to register Wi-Fi callback: ${e.javaClass.simpleName}")
        }
    }

    @Synchronized
    fun stop() {
        val cb = callback ?: return
        callback = null
        try {
            connectivityManager?.unregisterNetworkCallback(cb)
        } catch (_: Exception) {
            // Ignore already-unregistered callback
        }
    }
}
