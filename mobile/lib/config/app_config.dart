class AppConfig {
  static const String appName = 'Voicemore';
  static const String defaultServerUrl = 'http://124.70.98.246:8108';
  static const String methodChannel = 'com.voicemore.app/keyboard';

  // SharedPreferences keys
  static const String keyServerUrl = 'server_url';
  static const String keyLanguage = 'language';

  // LLM 文本纠错配置 keys
  static const String keyCorrectionEnabled = 'correction_enabled';
  static const String keyCorrectionApiKey = 'correction_api_key';
  static const String keyCorrectionEndpoint = 'correction_endpoint';
  static const String keyCorrectionModel = 'correction_model';

  // API paths (自定义 HTTP ASR - 麟动语音)
  static const String apiRecognize = '/yuque/v1/wave/asr';
  static const String apiHealth = '/api/v1/health';

  // LLM 纠错默认配置
  static const String defaultCorrectionEndpoint =
      'https://dashscope.aliyuncs.com/compatible-mode/v1';
  static const String defaultCorrectionModel = 'qwen-plus';

  // Supported languages
  static const List<Map<String, String>> supportedLanguages = [
    {'code': 'auto', 'label': '自动检测'},
    {'code': 'zh', 'label': '中文'},
    {'code': 'en', 'label': 'English'},
    {'code': 'ja', 'label': '日本語'},
    {'code': 'ko', 'label': '한국어'},
    {'code': 'yue', 'label': '粤语'},
  ];
}
