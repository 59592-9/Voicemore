import 'package:flutter/foundation.dart';
import 'package:permission_handler/permission_handler.dart';

class PermissionService extends ChangeNotifier {
  bool _microphoneGranted = false;

  bool get microphoneGranted => _microphoneGranted;

  Future<void> checkMicrophonePermission() async {
    final status = await Permission.microphone.status;
    _microphoneGranted = status.isGranted;
    notifyListeners();
  }

  Future<bool> requestMicrophonePermission() async {
    final status = await Permission.microphone.request();
    _microphoneGranted = status.isGranted;
    notifyListeners();

    if (status.isPermanentlyDenied) {
      await openAppSettings();
    }

    return _microphoneGranted;
  }
}
