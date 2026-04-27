import 'dart:io';
import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:shared_preferences/shared_preferences.dart';
import '../config/app_config.dart';

class KeyboardService extends ChangeNotifier {
  static const _channel = MethodChannel(AppConfig.methodChannel);

  bool _keyboardEnabled = false;
  String _serverUrl = AppConfig.defaultServerUrl;
  String _language = 'auto';

  // LLM 文本纠错配置
  bool _correctionEnabled = false;
  String _correctionApiKey = '';
  String _correctionEndpoint = AppConfig.defaultCorrectionEndpoint;
  String _correctionModel = AppConfig.defaultCorrectionModel;

  bool get keyboardEnabled => _keyboardEnabled;
  String get serverUrl => _serverUrl;
  String get language => _language;
  bool get correctionEnabled => _correctionEnabled;
  String get correctionApiKey => _correctionApiKey;
  String get correctionEndpoint => _correctionEndpoint;
  String get correctionModel => _correctionModel;

  Future<void> init() async {
    final prefs = await SharedPreferences.getInstance();
    final savedUrl = prefs.getString(AppConfig.keyServerUrl);
    // 自动迁移：如果保存的是旧的本地地址，重置为新的默认地址
    if (savedUrl == null ||
        savedUrl.contains('192.168.') ||
        savedUrl.contains('10.0.') ||
        savedUrl.contains('localhost') ||
        savedUrl.contains('127.0.0.1')) {
      _serverUrl = AppConfig.defaultServerUrl;
      await prefs.setString(AppConfig.keyServerUrl, AppConfig.defaultServerUrl);
    } else {
      _serverUrl = savedUrl;
    }
    _language = prefs.getString(AppConfig.keyLanguage) ?? 'auto';
    _correctionEnabled = prefs.getBool(AppConfig.keyCorrectionEnabled) ?? false;
    _correctionApiKey = prefs.getString(AppConfig.keyCorrectionApiKey) ?? '';
    // 自动迁移：如果保存的是旧的阿里云默认地址，重置为麟动语音纠正模型
    final savedEndpoint = prefs.getString(AppConfig.keyCorrectionEndpoint);
    if (savedEndpoint == null ||
        savedEndpoint == 'https://dashscope.aliyuncs.com/compatible-mode/v1') {
      _correctionEndpoint = AppConfig.defaultCorrectionEndpoint;
      await prefs.setString(AppConfig.keyCorrectionEndpoint, AppConfig.defaultCorrectionEndpoint);
    } else {
      _correctionEndpoint = savedEndpoint;
    }
    final savedModel = prefs.getString(AppConfig.keyCorrectionModel);
    if (savedModel == null || savedModel == 'qwen-plus') {
      _correctionModel = AppConfig.defaultCorrectionModel;
      await prefs.setString(AppConfig.keyCorrectionModel, AppConfig.defaultCorrectionModel);
    } else {
      _correctionModel = savedModel;
    }
    await checkKeyboardEnabled();
    notifyListeners();
  }

  Future<void> checkKeyboardEnabled() async {
    try {
      if (Platform.isAndroid) {
        final result = await _channel.invokeMethod<bool>('isKeyboardEnabled');
        _keyboardEnabled = result ?? false;
      } else if (Platform.isIOS) {
        final prefs = await SharedPreferences.getInstance();
        _keyboardEnabled = prefs.getBool('keyboard_setup_done') ?? false;
      }
    } on PlatformException {
      _keyboardEnabled = false;
    }
    notifyListeners();
  }

  Future<void> openKeyboardSettings() async {
    try {
      if (Platform.isAndroid) {
        await _channel.invokeMethod('openKeyboardSettings');
      } else if (Platform.isIOS) {
        await _channel.invokeMethod('openKeyboardSettings');
      }
    } on PlatformException catch (e) {
      debugPrint('Failed to open keyboard settings: $e');
    }
  }

  Future<void> setServerUrl(String url) async {
    _serverUrl = url;
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(AppConfig.keyServerUrl, url);
    notifyListeners();
  }

  Future<void> setLanguage(String lang) async {
    _language = lang;
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(AppConfig.keyLanguage, lang);
    notifyListeners();
  }

  Future<void> setCorrectionEnabled(bool enabled) async {
    _correctionEnabled = enabled;
    final prefs = await SharedPreferences.getInstance();
    await prefs.setBool(AppConfig.keyCorrectionEnabled, enabled);
    notifyListeners();
  }

  Future<void> setCorrectionApiKey(String apiKey) async {
    _correctionApiKey = apiKey;
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(AppConfig.keyCorrectionApiKey, apiKey);
    notifyListeners();
  }

  Future<void> setCorrectionEndpoint(String endpoint) async {
    _correctionEndpoint = endpoint;
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(AppConfig.keyCorrectionEndpoint, endpoint);
    notifyListeners();
  }

  Future<void> setCorrectionModel(String model) async {
    _correctionModel = model;
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(AppConfig.keyCorrectionModel, model);
    notifyListeners();
  }

  Future<void> markKeyboardSetupDone() async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.setBool('keyboard_setup_done', true);
    _keyboardEnabled = true;
    notifyListeners();
  }
}
