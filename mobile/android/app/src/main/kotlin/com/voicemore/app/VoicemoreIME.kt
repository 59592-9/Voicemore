package com.voicemore.app

import android.content.Context
import android.graphics.Color
import android.inputmethodservice.InputMethodService
import android.media.AudioFormat
import android.media.AudioRecord
import android.media.MediaRecorder
import android.os.Handler
import android.os.Looper
import android.view.MotionEvent
import android.view.View
import android.widget.Button
import android.widget.ImageButton
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONArray
import org.json.JSONObject
import java.io.ByteArrayOutputStream
import java.io.DataOutputStream
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

class VoicemoreIME : InputMethodService() {

    companion object {
        private const val SAMPLE_RATE = 16000
        private const val CHANNEL_CONFIG = AudioFormat.CHANNEL_IN_MONO
        private const val AUDIO_FORMAT = AudioFormat.ENCODING_PCM_16BIT
        private const val PREFS_NAME = "FlutterSharedPreferences"
        private const val KEY_SERVER_URL = "flutter.server_url"
        private const val KEY_CORRECTION_ENABLED = "flutter.correction_enabled"
        private const val KEY_CORRECTION_API_KEY = "flutter.correction_api_key"
        private const val KEY_CORRECTION_ENDPOINT = "flutter.correction_endpoint"
        private const val KEY_CORRECTION_MODEL = "flutter.correction_model"
        private const val DEFAULT_SERVER_URL = "http://124.70.98.246:8108"
        private const val API_PATH = "/yuque/v1/wave/asr"
        private const val DEFAULT_CORRECTION_ENDPOINT = "http://124.70.98.246:30015/v1"
        private const val DEFAULT_CORRECTION_MODEL = "qwen3-4b-correct"
        private const val CORRECTION_SYSTEM_PROMPT =
            "将ASR识别文本书面化：删除语气词（呃嗯啊等）和填充词，修正口语重复，输出规范书面文字，保持原意和语序不变。原文已是书面体则直接返回。"
        private const val BAR_COUNT = 6
    }

    private val executor = Executors.newSingleThreadExecutor()
    private val mainHandler = Handler(Looper.getMainLooper())

    private var audioRecord: AudioRecord? = null
    private var isRecording = false
    private val audioBuffer = ByteArrayOutputStream()

    // UI references
    private lateinit var tvHint: TextView
    private lateinit var tvStatus: TextView
    private lateinit var tvResult: TextView
    private lateinit var btnRecord: Button
    private lateinit var ivMic: ImageView
    private lateinit var waveformContainer: LinearLayout
    private lateinit var btnClose: ImageButton

    override fun onCreateInputView(): View {
        val view = layoutInflater.inflate(R.layout.keyboard_view, null)

        tvHint = view.findViewById(R.id.tv_hint)
        tvStatus = view.findViewById(R.id.tv_status)
        tvResult = view.findViewById(R.id.tv_result)
        btnRecord = view.findViewById(R.id.btn_record)
        ivMic = view.findViewById(R.id.iv_mic)
        waveformContainer = view.findViewById(R.id.waveform_container)
        btnClose = view.findViewById(R.id.btn_close)

        setupWaveformBars()
        setupRecordButton()

        btnClose.setOnClickListener {
            requestHideSelf(0)
        }

        return view
    }

    private fun setupWaveformBars() {
        waveformContainer.removeAllViews()
        val density = resources.displayMetrics.density
        val barWidthPx = (3 * density).toInt()
        val barMarginPx = (4 * density).toInt()
        repeat(BAR_COUNT) {
            val bar = View(this)
            val params = LinearLayout.LayoutParams(barWidthPx, (8 * density).toInt()).apply {
                setMargins(barMarginPx, 0, barMarginPx, 0)
            }
            bar.layoutParams = params
            bar.setBackgroundColor(Color.WHITE)
            bar.tag = "wave_bar"
            waveformContainer.addView(bar)
        }
    }

    private fun setupRecordButton() {
        btnRecord.setOnTouchListener { _, event ->
            when (event.action) {
                MotionEvent.ACTION_DOWN -> {
                    startRecording()
                    true
                }
                MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
                    stopRecording()
                    true
                }
                else -> false
            }
        }
    }

    private fun startRecording() {
        if (isRecording) return
        isRecording = true
        audioBuffer.reset()

        setUIState(State.RECORDING)

        val bufferSize = AudioRecord.getMinBufferSize(SAMPLE_RATE, CHANNEL_CONFIG, AUDIO_FORMAT)
        audioRecord = AudioRecord(
            MediaRecorder.AudioSource.MIC,
            SAMPLE_RATE,
            CHANNEL_CONFIG,
            AUDIO_FORMAT,
            bufferSize
        )
        audioRecord?.startRecording()

        executor.execute {
            val buf = ByteArray(bufferSize)
            while (isRecording) {
                val read = audioRecord?.read(buf, 0, buf.size) ?: 0
                if (read > 0) {
                    audioBuffer.write(buf, 0, read)
                }
                animateWaveBars()
            }
        }
    }

    private fun stopRecording() {
        if (!isRecording) return
        isRecording = false
        audioRecord?.stop()
        audioRecord?.release()
        audioRecord = null

        setUIState(State.PROCESSING)

        val pcmData = audioBuffer.toByteArray()
        val wavData = pcmToWav(pcmData, SAMPLE_RATE, 1, 16)

        executor.execute {
            // 第一步: ASR 识别
            val asrResult = sendAudioToServer(wavData)
            if (asrResult == null) {
                mainHandler.post {
                    tvHint.text = "识别失败，请重试"
                    tvStatus.text = "ERROR"
                    ivMic.visibility = View.VISIBLE
                    waveformContainer.visibility = View.INVISIBLE
                    mainHandler.postDelayed({ setUIState(State.IDLE) }, 2000)
                }
                return@execute
            }
            if (asrResult.isEmpty()) {
                mainHandler.post {
                    tvHint.text = "未识别到语音"
                    tvStatus.text = ""
                    ivMic.visibility = View.VISIBLE
                    waveformContainer.visibility = View.INVISIBLE
                    mainHandler.postDelayed({ setUIState(State.IDLE) }, 1500)
                }
                return@execute
            }

            // 第二步: LLM 文本纠错（可选）
            val finalResult = if (isCorrectionEnabled() && asrResult.length >= 5) {
                mainHandler.post {
                    tvStatus.text = "CORRECTING..."
                    tvHint.text = "纠错中..."
                }
                correctText(asrResult) ?: asrResult
            } else {
                asrResult
            }

            mainHandler.post {
                currentInputConnection?.commitText(finalResult, 1)
                setUIState(State.DONE, finalResult)
            }
        }
    }

    private enum class State { IDLE, RECORDING, PROCESSING, DONE }

    private fun setUIState(state: State, text: String = "") {
        mainHandler.post {
            when (state) {
                State.IDLE -> {
                    tvHint.text = "按住 说话"
                    tvStatus.text = ""
                    tvResult.visibility = View.GONE
                    btnRecord.setBackgroundResource(R.drawable.mic_button_bg)
                    ivMic.visibility = View.VISIBLE
                    waveformContainer.visibility = View.INVISIBLE
                }
                State.RECORDING -> {
                    tvHint.text = "松开 停止"
                    tvStatus.text = "LISTENING..."
                    tvResult.visibility = View.GONE
                    btnRecord.setBackgroundResource(R.drawable.mic_button_bg)
                    ivMic.visibility = View.INVISIBLE
                    waveformContainer.visibility = View.VISIBLE
                }
                State.PROCESSING -> {
                    tvHint.text = "识别中..."
                    tvStatus.text = "PROCESSING"
                    tvResult.visibility = View.GONE
                    ivMic.visibility = View.VISIBLE
                    waveformContainer.visibility = View.INVISIBLE
                }
                State.DONE -> {
                    tvHint.text = "完成"
                    tvStatus.text = "AUTO-FORMATTED"
                    if (text.isNotEmpty()) {
                        tvResult.text = text
                        tvResult.visibility = View.VISIBLE
                    }
                    ivMic.visibility = View.VISIBLE
                    waveformContainer.visibility = View.INVISIBLE
                    mainHandler.postDelayed({ setUIState(State.IDLE) }, 2000)
                }
            }
        }
    }

    private fun animateWaveBars() {
        mainHandler.post {
            val density = resources.displayMetrics.density
            for (i in 0 until waveformContainer.childCount) {
                val bar = waveformContainer.getChildAt(i)
                val randomHeight = ((6 + Math.random() * 20) * density).toInt()
                val params = bar.layoutParams as LinearLayout.LayoutParams
                params.height = randomHeight
                bar.layoutParams = params
            }
        }
    }

    // ─── 配置读取 ────────────────────────────────────────────────────────────

    private fun getPrefs() = getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)

    private fun getServerUrl(): String =
        getPrefs().getString(KEY_SERVER_URL, DEFAULT_SERVER_URL) ?: DEFAULT_SERVER_URL

    private fun isCorrectionEnabled(): Boolean =
        getPrefs().getBoolean(KEY_CORRECTION_ENABLED, false)

    private fun getCorrectionApiKey(): String =
        getPrefs().getString(KEY_CORRECTION_API_KEY, "") ?: ""

    private fun getCorrectionEndpoint(): String =
        getPrefs().getString(KEY_CORRECTION_ENDPOINT, DEFAULT_CORRECTION_ENDPOINT)
            ?: DEFAULT_CORRECTION_ENDPOINT

    private fun getCorrectionModel(): String =
        getPrefs().getString(KEY_CORRECTION_MODEL, DEFAULT_CORRECTION_MODEL)
            ?: DEFAULT_CORRECTION_MODEL

    // ─── ASR 识别 ────────────────────────────────────────────────────────────

    /**
     * 调用自定义 HTTP ASR 接口（麟动语音）
     * 参考: toapp/docs/api-integration-guide.md § 4
     *
     * POST <endpoint>?model=paraformer
     * Content-Type: multipart/form-data
     * 字段名: file, Content-Type: application/octet-stream
     */
    private fun sendAudioToServer(wavData: ByteArray): String? {
        val serverUrl = getServerUrl()
        val urlStr = "$serverUrl$API_PATH?model=paraformer"
        android.util.Log.d("VoicemoreIME", "ASR request: $urlStr, wavSize=${wavData.size}")

        // 最多重试 3 次
        repeat(3) { attempt ->
            try {
                val requestBody = MultipartBody.Builder()
                    .setType(MultipartBody.FORM)
                    .addFormDataPart(
                        "file",
                        "audio.wav",
                        wavData.toRequestBody("application/octet-stream".toMediaType())
                    )
                    .build()

                val client = OkHttpClient.Builder()
                    .connectTimeout(15, TimeUnit.SECONDS)
                    .readTimeout(60, TimeUnit.SECONDS)
                    .writeTimeout(60, TimeUnit.SECONDS)
                    .retryOnConnectionFailure(true)
                    .build()

                val request = Request.Builder()
                    .url(urlStr)
                    .post(requestBody)
                    .header("Accept", "application/json")
                    .header("User-Agent", "VoicemoreAndroid/1.0")
                    .header("Connection", "close")
                    .build()

                val response = client.newCall(request).execute()
                val body = response.body?.string() ?: ""

                if (!response.isSuccessful) {
                    android.util.Log.e("VoicemoreIME", "ASR error ${response.code}: $body")
                    return null
                }

                android.util.Log.d("VoicemoreIME", "ASR response: $body")
                return parseAsrResponse(body)
            } catch (e: Exception) {
                android.util.Log.e("VoicemoreIME", "sendAudioToServer attempt ${attempt+1} failed: ${e.message}")
                if (attempt < 2) Thread.sleep(1000)
            }
        }
        return null
    }

    /**
     * 解析 ASR 响应，支持两种格式：
     * 格式一: {"code": "200", "data": {"text": "..."}}
     * 格式二: {"text": "..."}
     */
    private fun parseAsrResponse(json: String): String? {
        return try {
            val obj = JSONObject(json)
            // 格式一：包装格式 {"code":"200","data":{"text":"..."}}
            if (obj.has("data")) {
                val data = obj.optJSONObject("data")
                if (data != null && data.has("text")) {
                    return data.optString("text", "")
                }
            }
            // 格式二：简单格式 {"text":"..."}
            if (obj.has("text")) {
                return obj.optString("text", "")
            }
            android.util.Log.w("VoicemoreIME", "parseAsrResponse: unexpected format: $json")
            null
        } catch (e: Exception) {
            android.util.Log.e("VoicemoreIME", "parseAsrResponse failed: $json", e)
            null
        }
    }

    // ─── LLM 文本纠错 ────────────────────────────────────────────────────────

    /**
     * 调用 OpenAI 兼容接口进行文本纠错
     * 参考: toapp/docs/api-integration-guide.md § 5
     *
     * POST <endpoint>/chat/completions
     * Content-Type: application/json
     * Authorization: Bearer <API_KEY>
     */
    /**
     * 调用 OpenAI 兼容接口进行文本纠错
     * 参考: toapp/docs/api-integration-guide.md § 5
     *
     * 触发条件：endpoint 和 model 均不为空，文本长度 >= 5
     * API Key 可选（无需鉴权的服务留空）
     * 超时：3 秒（参考文档 § 5.1 timeoutMs: 3000）
     * 包含 extra_body.enable_thinking: false 防止思维链输出
     */
    private fun correctText(text: String): String? {
        val apiKey = getCorrectionApiKey()
        val endpoint = getCorrectionEndpoint()
        val model = getCorrectionModel()

        // 触发条件：endpoint 和 model 均不为空
        if (endpoint.isEmpty() || model.isEmpty()) {
            android.util.Log.w("VoicemoreIME", "Correction endpoint/model not set, skipping")
            return null
        }

        return try {
            val url = if (endpoint.endsWith("/chat/completions")) endpoint
                      else "$endpoint/chat/completions"

            // 按文档 § 5.3 构建请求体，包含 extra_body.enable_thinking: false
            val payload = JSONObject().apply {
                put("model", model)
                put("messages", JSONArray().apply {
                    put(JSONObject().apply {
                        put("role", "system")
                        put("content", CORRECTION_SYSTEM_PROMPT)
                    })
                    put(JSONObject().apply {
                        put("role", "user")
                        put("content", text)
                    })
                })
                put("temperature", 0.7)
                put("top_p", 0.8)
                // 禁用思维链，避免 <think> 标签污染输出
                put("extra_body", JSONObject().apply {
                    put("enable_thinking", false)
                })
            }

            val requestBody = payload.toString()
                .toRequestBody("application/json; charset=utf-8".toMediaType())

            // 超时 3 秒（文档 § 5.1 timeoutMs: 3000）
            val correctionClient = OkHttpClient.Builder()
                .connectTimeout(3, TimeUnit.SECONDS)
                .readTimeout(3, TimeUnit.SECONDS)
                .writeTimeout(3, TimeUnit.SECONDS)
                .build()

            // API Key 可选：有则发送 Authorization 头，无则不发送
            val requestBuilder = Request.Builder()
                .url(url)
                .post(requestBody)
                .header("Accept", "application/json")
            if (apiKey.isNotEmpty()) {
                requestBuilder.header("Authorization", "Bearer $apiKey")
            }
            val request = requestBuilder.build()

            val response = correctionClient.newCall(request).execute()
            val body = response.body?.string() ?: ""

            if (!response.isSuccessful) {
                android.util.Log.e("VoicemoreIME", "Correction error ${response.code}: $body")
                return null
            }

            android.util.Log.d("VoicemoreIME", "Correction response: $body")
            parseCorrectionResponse(body) ?: text
        } catch (e: Exception) {
            android.util.Log.e("VoicemoreIME", "correctText failed: ${e.message}", e)
            null
        }
    }

    /**
     * 解析 OpenAI 兼容格式响应
     * {"choices": [{"message": {"content": "..."}}]}
     * 自动剥离 <think>...</think> 思维链标签
     */
    private fun parseCorrectionResponse(json: String): String? {
        return try {
            val obj = JSONObject(json)
            val choices = obj.optJSONArray("choices") ?: return null
            if (choices.length() == 0) return null
            val message = choices.getJSONObject(0).optJSONObject("message") ?: return null
            var content = message.optString("content", "")
            // 剥离思维链标签 <think>...</think>
            content = content.replace(Regex("(?s)<think>.*?</think>\\s*"), "").trim()
            if (content.isEmpty()) null else content
        } catch (e: Exception) {
            android.util.Log.e("VoicemoreIME", "parseCorrectionResponse failed: $json", e)
            null
        }
    }

    // ─── WAV 编码 ────────────────────────────────────────────────────────────

    /**
     * 将 PCM 数据转换为 WAV 格式
     * 规格: 16kHz, 16-bit, mono, 小端序
     */
    private fun pcmToWav(pcm: ByteArray, sampleRate: Int, channels: Int, bitsPerSample: Int): ByteArray {
        val out = ByteArrayOutputStream()
        val dos = DataOutputStream(out)
        val dataSize = pcm.size
        val byteRate = sampleRate * channels * bitsPerSample / 8

        fun writeLE16(v: Int) {
            dos.write(v and 0xFF)
            dos.write((v shr 8) and 0xFF)
        }
        fun writeLE32(v: Int) {
            dos.write(v and 0xFF)
            dos.write((v shr 8) and 0xFF)
            dos.write((v shr 16) and 0xFF)
            dos.write((v shr 24) and 0xFF)
        }

        dos.writeBytes("RIFF")
        writeLE32(36 + dataSize)
        dos.writeBytes("WAVE")
        dos.writeBytes("fmt ")
        writeLE32(16)
        writeLE16(1)          // PCM
        writeLE16(channels)
        writeLE32(sampleRate)
        writeLE32(byteRate)
        writeLE16(channels * bitsPerSample / 8)
        writeLE16(bitsPerSample)
        dos.writeBytes("data")
        writeLE32(dataSize)
        dos.write(pcm)
        dos.flush()

        return out.toByteArray()
    }

    override fun onDestroy() {
        super.onDestroy()
        isRecording = false
        audioRecord?.release()
        executor.shutdown()
    }
}
