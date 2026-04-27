package com.voicemore.app

import android.content.Intent
import android.os.Build
import android.provider.Settings
import android.view.inputmethod.InputMethodManager
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

class MainActivity : FlutterActivity() {
    private val CHANNEL = "com.voicemore.app/keyboard"

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)

        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, CHANNEL)
            .setMethodCallHandler { call, result ->
                when (call.method) {
                    "isKeyboardEnabled" -> {
                        result.success(isVoicemoreKeyboardEnabled())
                    }
                    "openKeyboardSettings" -> {
                        openInputMethodSettings()
                        result.success(null)
                    }
                    else -> {
                        result.notImplemented()
                    }
                }
            }
    }

    private fun isVoicemoreKeyboardEnabled(): Boolean {
        return try {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
                // Android 14+ (API 34+): 使用 InputMethodManager
                val imm = getSystemService(INPUT_METHOD_SERVICE) as InputMethodManager
                val enabledInputMethods = imm.enabledInputMethodList
                enabledInputMethods.any { it.packageName == "com.voicemore.app" }
            } else {
                // Android 13 及以下: 使用 Settings.Secure
                val enabledInputMethods = Settings.Secure.getString(
                    contentResolver,
                    Settings.Secure.ENABLED_INPUT_METHODS
                ) ?: return false
                enabledInputMethods.contains("com.voicemore.app")
            }
        } catch (e: Exception) {
            // 如果检查失败，返回 false 而不是崩溃
            false
        }
    }

    private fun openInputMethodSettings() {
        val intent = Intent(Settings.ACTION_INPUT_METHOD_SETTINGS)
        intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        startActivity(intent)
    }
}
