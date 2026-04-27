import 'dart:convert';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:http/http.dart' as http;
import '../config/app_config.dart';
import '../services/keyboard_service.dart';

class ServerStatusCard extends StatefulWidget {
  const ServerStatusCard({super.key});

  @override
  State<ServerStatusCard> createState() => _ServerStatusCardState();
}

class _ServerStatusCardState extends State<ServerStatusCard> {
  bool _checking = false;
  bool? _connected;
  String? _engineInfo;

  @override
  void initState() {
    super.initState();
    _checkServer();
  }

  Future<void> _checkServer() async {
    final kbService = context.read<KeyboardService>();
    final url = kbService.serverUrl;

    setState(() {
      _checking = true;
      _connected = null;
    });

    try {
      // 先尝试标准健康检查接口
      try {
        final response = await http
            .get(Uri.parse('$url${AppConfig.apiHealth}'))
            .timeout(const Duration(seconds: 5));
        final body = jsonDecode(response.body);

        if (body['code'] == 0) {
          final data = body['data'];
          setState(() {
            _connected = data['model_loaded'] == true;
            _engineInfo = '${data['engine']} · ${data['hardware']}';
          });
          return;
        }
      } catch (_) {
        // 健康检查失败，尝试直接 GET 识别接口
      }

      // 麟动语音等第三方 API 没有健康检查接口
      // 用 GET 请求识别接口，405 表示服务器在线
      final response = await http
          .get(Uri.parse('$url${AppConfig.apiRecognize}'))
          .timeout(const Duration(seconds: 5));

      if (response.statusCode == 405 || response.statusCode == 200 || response.statusCode == 400) {
        // 405 = Method Not Allowed (服务器在线，只是需要 POST)
        // 400 = Bad Request (服务器在线，参数不对)
        setState(() {
          _connected = true;
          _engineInfo = '麟动语音 · 云端';
        });
      } else {
        setState(() {
          _connected = false;
          _engineInfo = null;
        });
      }
    } catch (_) {
      setState(() {
        _connected = false;
        _engineInfo = null;
      });
    } finally {
      setState(() => _checking = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final kbService = context.watch<KeyboardService>();

    final IconData icon;
    final Color iconColor;
    final String subtitle;

    if (_checking) {
      icon = Icons.cloud_sync;
      iconColor = theme.colorScheme.outline;
      subtitle = '检测中...';
    } else if (_connected == true) {
      icon = Icons.cloud_done;
      iconColor = theme.colorScheme.primary;
      subtitle = '已连接 · ${_engineInfo ?? ""}';
    } else {
      icon = Icons.cloud_off;
      iconColor = theme.colorScheme.error;
      subtitle = '未连接 (${kbService.serverUrl})';
    }

    return Card(
      child: ListTile(
        leading: Icon(icon, color: iconColor),
        title: const Text('服务端连接'),
        subtitle: Text(subtitle),
        trailing: _checking
            ? const SizedBox(
                width: 20,
                height: 20,
                child: CircularProgressIndicator(strokeWidth: 2),
              )
            : _connected == true
                ? Icon(Icons.check_circle, color: theme.colorScheme.primary)
                : IconButton(
                    icon: const Icon(Icons.refresh),
                    onPressed: _checkServer,
                    tooltip: '重试',
                  ),
      ),
    );
  }
}
