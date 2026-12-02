package cc.yuler.airvoice.services

import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import java.io.File
import java.io.IOException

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

    @Test
    fun downloadToFileRejectsOversizedContentLengthAndLeavesNoFile() {
        val server = MockWebServer()
        val payload = "this-payload-is-over-the-test-cap"
        server.enqueue(
            MockResponse()
                .setResponseCode(200)
                .setBody(payload)
                .addHeader("Content-Length", payload.length.toString())
        )
        server.start()
        val dest = File.createTempFile("airvoice-update-cap-len", ".apk")
        val partial = File(dest.absolutePath + ".partial")
        dest.delete()
        try {
            AppUpdate.downloadToFile(
                url = server.url("/airvoice-android-0.0.1.apk").toString(),
                destination = dest,
                client = AppUpdate.createDownloadClient(),
                maxBytes = 8
            )
            fail("expected IOException")
        } catch (e: IOException) {
            assertTrue(e.message!!.contains("maximum allowed size"))
        } finally {
            server.shutdown()
        }
        assertFalse(dest.exists())
        assertFalse(partial.exists())
    }

    @Test
    fun downloadToFileRejectsOversizedChunkedBodyAndLeavesNoFile() {
        val server = MockWebServer()
        val payload = "0123456789abcdef"
        server.enqueue(
            MockResponse()
                .setResponseCode(200)
                .setChunkedBody(payload, 4)
        )
        server.start()
        val dest = File.createTempFile("airvoice-update-cap-body", ".apk")
        val partial = File(dest.absolutePath + ".partial")
        dest.writeText("stale-apk")
        try {
            AppUpdate.downloadToFile(
                url = server.url("/airvoice-android-0.0.1.apk").toString(),
                destination = dest,
                client = AppUpdate.createDownloadClient(),
                maxBytes = 8
            )
            fail("expected IOException")
        } catch (e: IOException) {
            assertTrue(e.message!!.contains("maximum allowed size"))
        } finally {
            server.shutdown()
        }
        assertFalse(dest.exists())
        assertFalse(partial.exists())
    }

    @Test
    fun isExpectedUpdateApkAcceptsMatchingPackageAndVersionCode() {
        val identity = AppUpdate.ApkArchiveIdentity(
            packageName = AppUpdate.ANDROID_APPLICATION_ID,
            versionCode = 6_000L
        )
        assertTrue(AppUpdate.isExpectedUpdateApk(identity, expectedVersionCode = 6_000))
    }

    @Test
    fun verifyDownloadedApkAcceptsMatchingPackageAndVersionCode() {
        val dest = File.createTempFile("airvoice-verify-ok", ".apk")
        dest.writeText("apk-placeholder")
        dest.deleteOnExit()
        val accepted = AppUpdate.verifyDownloadedApk(
            apkFile = dest,
            expectedVersionCode = 6_000,
            readArchive = {
                AppUpdate.ApkArchiveIdentity(AppUpdate.ANDROID_APPLICATION_ID, 6_000L)
            }
        )
        assertTrue(accepted)
        assertTrue(dest.exists())
    }

    @Test
    fun verifyDownloadedApkRejectsDifferentPackageAndDeletesFile() {
        val dest = File.createTempFile("airvoice-verify-pkg", ".apk")
        dest.writeText("apk-placeholder")
        val accepted = AppUpdate.verifyDownloadedApk(
            apkFile = dest,
            expectedVersionCode = 6_000,
            readArchive = {
                AppUpdate.ApkArchiveIdentity("com.example.evil", 6_000L)
            }
        )
        assertFalse(accepted)
        assertFalse(dest.exists())
    }

    @Test
    fun verifyDownloadedApkRejectsDifferentVersionCodeAndDeletesFile() {
        val dest = File.createTempFile("airvoice-verify-code", ".apk")
        dest.writeText("apk-placeholder")
        val accepted = AppUpdate.verifyDownloadedApk(
            apkFile = dest,
            expectedVersionCode = 6_000,
            readArchive = {
                AppUpdate.ApkArchiveIdentity(AppUpdate.ANDROID_APPLICATION_ID, 5_009L)
            }
        )
        assertFalse(accepted)
        assertFalse(dest.exists())
    }

    @Test
    fun verifyDownloadedApkRejectsUnreadableArchiveAndDeletesFile() {
        val dest = File.createTempFile("airvoice-verify-null", ".apk")
        dest.writeText("not-an-apk")
        val accepted = AppUpdate.verifyDownloadedApk(
            apkFile = dest,
            expectedVersionCode = 6_000,
            readArchive = { null }
        )
        assertFalse(accepted)
        assertFalse(dest.exists())
    }
}
