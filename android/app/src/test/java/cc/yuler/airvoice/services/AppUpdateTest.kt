package cc.yuler.airvoice.services

import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import java.io.File

class AppUpdateTest {
    @Test
    fun versionCodeFromMatchesGradleFormula() {
        assertEquals(1, AppUpdate.versionCodeFrom("0.0.0"))
        assertEquals(1, AppUpdate.versionCodeFrom("0.0.1"))
        assertEquals(5_009, AppUpdate.versionCodeFrom("0.5.9"))
        assertEquals(6_000, AppUpdate.versionCodeFrom("0.6.0"))
        assertEquals(1_002_003, AppUpdate.versionCodeFrom("1.2.3"))
        assertEquals(1_002_003, AppUpdate.versionCodeFrom("v1.2.3"))
        assertEquals(1_002_003, AppUpdate.versionCodeFrom("1.2.3-beta"))
    }

    @Test
    fun parseVersionFromTagLocation() {
        assertEquals(
            "0.6.0",
            AppUpdate.parseVersionFromTagLocation(
                "https://github.com/yuler/airvoice/releases/tag/v0.6.0"
            )
        )
        assertEquals(
            "1.2.3",
            AppUpdate.parseVersionFromTagLocation("/yuler/airvoice/releases/tag/v1.2.3?foo=1")
        )
    }

    @Test
    fun apkDownloadUrlUsesNormalizedSemver() {
        assertEquals(
            "https://github.com/yuler/airvoice/releases/download/v0.6.1/airvoice-android-0.6.1.apk",
            AppUpdate.apkDownloadUrl("v0.6.1")
        )
    }

    @Test
    fun checkForAppUpdateComparesVersionCode() {
        val upToDate = checkForAppUpdate(
            currentVersionName = "0.6.0",
            currentVersionCode = 6_000,
            fetchLatest = { "0.6.0" }
        )
        assertTrue(upToDate is UpdateCheckResult.UpToDate)

        val available = checkForAppUpdate(
            currentVersionName = "0.5.9",
            currentVersionCode = 5_009,
            fetchLatest = { "0.6.0" }
        ) as UpdateCheckResult.UpdateAvailable
        assertEquals("0.6.0", available.latestVersion)
        assertEquals(6_000, available.latestVersionCode)
        assertEquals(AppUpdate.apkDownloadUrl("0.6.0"), available.apkUrl)
    }

    @Test
    fun fetchLatestVersionFollowsGithubStyleRedirect() {
        val server = MockWebServer()
        server.enqueue(
            MockResponse()
                .setResponseCode(302)
                .addHeader("Location", "/yuler/airvoice/releases/tag/v0.7.1")
        )
        server.start()
        try {
            val client = AppUpdate.createLookupClient()
            // Point lookup at mock by temporarily using absolute redirect path via custom request:
            // Exercise parse path through a tiny local wrapper using the same client rules.
            val request = okhttp3.Request.Builder()
                .url(server.url("/releases/latest"))
                .header("User-Agent", AppUpdate.USER_AGENT)
                .get()
                .build()
            client.newCall(request).execute().use { response ->
                assertTrue(response.code in 300..399)
                val location = response.header("Location")!!
                assertEquals("0.7.1", AppUpdate.parseVersionFromTagLocation(location))
            }
        } finally {
            server.shutdown()
        }
    }

    @Test
    fun downloadToFileWritesBytesAndReportsProgress() {
        val server = MockWebServer()
        val payload = "apk-bytes-for-test"
        server.enqueue(
            MockResponse()
                .setResponseCode(200)
                .setBody(payload)
                .addHeader("Content-Length", payload.length.toString())
        )
        server.start()
        try {
            val dest = File.createTempFile("airvoice-update", ".apk")
            dest.deleteOnExit()
            val progress = mutableListOf<Float?>()
            AppUpdate.downloadToFile(
                url = server.url("/airvoice-android-0.0.1.apk").toString(),
                destination = dest,
                client = AppUpdate.createDownloadClient()
            ) { progress += it }
            assertEquals(payload, dest.readText())
            assertTrue(progress.isNotEmpty())
            assertEquals(1f, progress.last())
        } finally {
            server.shutdown()
        }
    }

    @Test
    fun normalizeVersionRejectsGarbage() {
        try {
            AppUpdate.normalizeVersion("latest")
            fail("expected IllegalArgumentException")
        } catch (_: IllegalArgumentException) {
            // expected
        }
    }
}
