package cc.yuler.airvoice.services

import okhttp3.OkHttpClient
import okhttp3.Request
import java.io.File
import java.io.IOException
import java.util.concurrent.TimeUnit
import kotlin.math.max

/** Shared GitHub release helpers for Android sideload updates. */
object AppUpdate {
    const val REPO_URL = "https://github.com/yuler/airvoice"
    const val LATEST_RELEASE_URL = "$REPO_URL/releases/latest"
    const val BROWSER_DOWNLOAD_URL = "https://airvoice.yuler.cc"
    const val USER_AGENT = "airvoice-android"

    private const val TAG_MARKER = "/releases/tag/"
    private val SEMVER_CORE = Regex("""^v?(\d+)\.(\d+)\.(\d+)(?:[-+].*)?$""")

    fun versionCodeFrom(semver: String): Int {
        val match = SEMVER_CORE.matchEntire(semver.trim())
            ?: throw IllegalArgumentException("Version must be X.Y.Z, got: $semver")
        val (major, minor, patch) = match.destructured
        val code = major.toInt() * 1_000_000 + minor.toInt() * 1_000 + patch.toInt()
        return max(code, 1)
    }

    fun normalizeVersion(tagOrVersion: String): String {
        val trimmed = tagOrVersion.trim()
        val match = SEMVER_CORE.matchEntire(trimmed)
            ?: throw IllegalArgumentException("invalid release tag: $tagOrVersion")
        val (major, minor, patch) = match.destructured
        return "$major.$minor.$patch"
    }

    fun parseVersionFromTagLocation(location: String): String {
        val path = location.substringBefore('?').substringBefore('#')
        val idx = path.indexOf(TAG_MARKER)
        require(idx >= 0) { "redirect location \"$location\" does not contain $TAG_MARKER" }
        var tag = path.substring(idx + TAG_MARKER.length).trim('/')
        val slash = tag.indexOf('/')
        if (slash >= 0) {
            tag = tag.substring(0, slash)
        }
        return normalizeVersion(tag)
    }

    fun apkDownloadUrl(version: String): String {
        val normalized = normalizeVersion(version)
        return "$REPO_URL/releases/download/v$normalized/airvoice-android-$normalized.apk"
    }

    fun createLookupClient(): OkHttpClient =
        OkHttpClient.Builder()
            .followRedirects(false)
            .followSslRedirects(false)
            .connectTimeout(20, TimeUnit.SECONDS)
            .readTimeout(20, TimeUnit.SECONDS)
            .callTimeout(30, TimeUnit.SECONDS)
            .build()

    fun createDownloadClient(): OkHttpClient =
        OkHttpClient.Builder()
            .followRedirects(true)
            .followSslRedirects(true)
            .connectTimeout(30, TimeUnit.SECONDS)
            .readTimeout(5, TimeUnit.MINUTES)
            .callTimeout(10, TimeUnit.MINUTES)
            .build()

    /**
     * Resolves the latest release tag via GitHub's `/releases/latest` redirect
     * (same approach as CLI `airvoice upgrade`).
     */
    fun fetchLatestVersion(
        client: OkHttpClient = createLookupClient()
    ): String {
        val request = Request.Builder()
            .url(LATEST_RELEASE_URL)
            .header("User-Agent", USER_AGENT)
            .get()
            .build()
        client.newCall(request).execute().use { response ->
            if (response.code !in 300..399) {
                throw IOException("unexpected status ${response.code} resolving latest release")
            }
            val location = response.header("Location")?.trim().orEmpty()
            if (location.isEmpty()) {
                throw IOException("latest release redirect missing Location header")
            }
            return parseVersionFromTagLocation(location)
        }
    }

    /**
     * Downloads [url] into [destination], reporting fractional progress when Content-Length is known.
     * Overwrites any existing file at [destination].
     */
    fun downloadToFile(
        url: String,
        destination: File,
        client: OkHttpClient = createDownloadClient(),
        onProgress: (Float?) -> Unit = {}
    ) {
        destination.parentFile?.mkdirs()
        if (destination.exists()) {
            destination.delete()
        }
        val partial = File(destination.absolutePath + ".partial")
        if (partial.exists()) {
            partial.delete()
        }

        val request = Request.Builder()
            .url(url)
            .header("User-Agent", USER_AGENT)
            .get()
            .build()

        client.newCall(request).execute().use { response ->
            if (!response.isSuccessful) {
                throw IOException("download failed with status ${response.code}")
            }
            val body = response.body ?: throw IOException("download response missing body")
            val total = body.contentLength().takeIf { it > 0L }
            body.byteStream().use { input ->
                partial.outputStream().use { output ->
                    val buffer = ByteArray(DEFAULT_BUFFER_SIZE)
                    var readTotal = 0L
                    while (true) {
                        val read = input.read(buffer)
                        if (read < 0) break
                        output.write(buffer, 0, read)
                        readTotal += read
                        if (total != null) {
                            onProgress((readTotal.toDouble() / total.toDouble()).toFloat().coerceIn(0f, 1f))
                        } else {
                            onProgress(null)
                        }
                    }
                    output.flush()
                }
            }
        }

        if (!partial.renameTo(destination)) {
            partial.copyTo(destination, overwrite = true)
            partial.delete()
        }
        onProgress(1f)
    }
}

sealed class UpdateCheckResult {
    data class UpToDate(val currentVersion: String) : UpdateCheckResult()
    data class UpdateAvailable(
        val currentVersion: String,
        val latestVersion: String,
        val latestVersionCode: Int,
        val apkUrl: String
    ) : UpdateCheckResult()
}

fun checkForAppUpdate(
    currentVersionName: String,
    currentVersionCode: Int,
    fetchLatest: () -> String = { AppUpdate.fetchLatestVersion() }
): UpdateCheckResult {
    val latestVersion = fetchLatest()
    val latestCode = AppUpdate.versionCodeFrom(latestVersion)
    return if (latestCode <= currentVersionCode) {
        UpdateCheckResult.UpToDate(currentVersionName)
    } else {
        UpdateCheckResult.UpdateAvailable(
            currentVersion = currentVersionName,
            latestVersion = latestVersion,
            latestVersionCode = latestCode,
            apkUrl = AppUpdate.apkDownloadUrl(latestVersion)
        )
    }
}
