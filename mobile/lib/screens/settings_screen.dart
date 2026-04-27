import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../config/app_config.dart';
import '../services/keyboard_service.dart';

class SettingsScreen extends StatefulWidget {
  const SettingsScreen({super.key});

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  late TextEditingController _urlController;
  late TextEditingController _apiKeyController;
  late TextEditingController _endpointController;
  late TextEditingController _modelController;
  bool _obscureApiKey = true;

  @override
  void initState() {
    super.initState();
    final kbService = context.read<KeyboardService>();
    _urlController = TextEditingController(text: kbService.serverUrl);
    _apiKeyController = TextEditingController(text: kbService.correctionApiKey);
    _endpointController = TextEditingController(text: kbService.correctionEndpoint);
    _modelController = TextEditingController(text: kbService.correctionModel);
  }

  @override
  void dispose() {
    _urlController.dispose();
    _apiKeyController.dispose();
    _endpointController.dispose();
    _modelController.dispose();
    super.dispose();
  }

  Future<void> _saveUrl() async {
    final url = _urlController.text.trim();
    if (url.isEmpty) return;
    final kbService = context.read<KeyboardService>();
    await kbService.setServerUrl(url);
    if (mounted) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('服务端地址已保存')),
      );
    }
  }

  Future<void> _saveCorrectionSettings() async {
    final kbService = context.read<KeyboardService>();
    await kbService.setCorrectionApiKey(_apiKeyController.text.trim());
    await kbService.setCorrectionEndpoint(_endpointController.text.trim());
    await kbService.setCorrectionModel(_modelController.text.trim());
    if (mounted) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('纠错配置已保存')),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    final kbService = context.watch<KeyboardService>();

    return Scaffold(
      appBar: AppBar(
        title: const Text('设置'),
      ),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          // ── 服务端地址 ──────────────────────────────────────────
          _sectionTitle('服务端地址'),
          const SizedBox(height: 8),
          TextField(
            controller: _urlController,
            decoration: const InputDecoration(
              hintText: 'http://124.70.98.246:8108',
              border: OutlineInputBorder(),
              prefixIcon: Icon(Icons.cloud),
            ),
            keyboardType: TextInputType.url,
          ),
          const SizedBox(height: 8),
          FilledButton.icon(
            onPressed: _saveUrl,
            icon: const Icon(Icons.save),
            label: const Text('保存地址'),
          ),

          const SizedBox(height: 24),

          // ── 识别语言 ────────────────────────────────────────────
          _sectionTitle('识别语言'),
          const SizedBox(height: 8),
          ...AppConfig.supportedLanguages.map((lang) {
            return RadioListTile<String>(
              title: Text(lang['label']!),
              value: lang['code']!,
              groupValue: kbService.language,
              dense: true,
              onChanged: (value) {
                if (value != null) kbService.setLanguage(value);
              },
            );
          }),

          const SizedBox(height: 24),

          // ── LLM 文本纠错 ────────────────────────────────────────
          _sectionTitle('LLM 文本纠错'),
          const SizedBox(height: 4),
          Text(
            'ASR 识别后，使用大语言模型去除语气词、修正口语重复，输出规范书面文字。',
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
                  color: Theme.of(context).colorScheme.onSurfaceVariant,
                ),
          ),
          const SizedBox(height: 12),

          // 开关
          Card(
            child: SwitchListTile(
              title: const Text('启用文本纠错'),
              subtitle: Text(
                kbService.correctionEnabled ? '已启用 · ${kbService.correctionModel}' : '已关闭',
                style: Theme.of(context).textTheme.bodySmall,
              ),
              value: kbService.correctionEnabled,
              onChanged: (v) => kbService.setCorrectionEnabled(v),
            ),
          ),

          if (kbService.correctionEnabled) ...[
            const SizedBox(height: 12),

            // API Key（可选）
            TextField(
              controller: _apiKeyController,
              obscureText: _obscureApiKey,
              decoration: InputDecoration(
                labelText: 'API Key（可选）',
                hintText: '无需鉴权的服务可留空',
                border: const OutlineInputBorder(),
                prefixIcon: const Icon(Icons.key),
                suffixIcon: IconButton(
                  icon: Icon(
                    _obscureApiKey ? Icons.visibility_off : Icons.visibility,
                  ),
                  onPressed: () => setState(() => _obscureApiKey = !_obscureApiKey),
                ),
              ),
            ),
            const SizedBox(height: 8),

            // Endpoint
            TextField(
              controller: _endpointController,
              decoration: const InputDecoration(
                labelText: 'API Endpoint',
                hintText: 'https://dashscope.aliyuncs.com/compatible-mode/v1',
                border: OutlineInputBorder(),
                prefixIcon: Icon(Icons.link),
              ),
              keyboardType: TextInputType.url,
            ),
            const SizedBox(height: 8),

            // Model
            TextField(
              controller: _modelController,
              decoration: const InputDecoration(
                labelText: '模型名称',
                hintText: 'qwen-plus',
                border: OutlineInputBorder(),
                prefixIcon: Icon(Icons.psychology),
              ),
            ),
            const SizedBox(height: 8),

            // 快捷选择模型
            Wrap(
              spacing: 8,
              children: [
                'qwen3-4b-correct',
                'qwen-plus',
                'qwen-turbo',
                'qwen-max',
              ].map((m) => ActionChip(
                    label: Text(m),
                    onPressed: () {
                      _modelController.text = m;
                    },
                  )).toList(),
            ),
            const SizedBox(height: 8),

            FilledButton.icon(
              onPressed: _saveCorrectionSettings,
              icon: const Icon(Icons.save),
              label: const Text('保存纠错配置'),
            ),

            const SizedBox(height: 8),
            Card(
              color: Theme.of(context).colorScheme.surfaceContainerHighest,
              child: Padding(
                padding: const EdgeInsets.all(12),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      '💡 提示',
                      style: Theme.of(context).textTheme.labelMedium?.copyWith(
                            fontWeight: FontWeight.bold,
                          ),
                    ),
                    const SizedBox(height: 4),
                    Text(
                      '• 麟动语音纠正: http://124.70.98.246:30015/v1\n'
                      '  模型: qwen3-4b-correct（无需 API Key）\n'
                      '• 阿里云百炼: dashscope.aliyuncs.com/compatible-mode/v1\n'
                      '  需要填写 API Key\n'
                      '• 文本 < 5 字时自动跳过纠错',
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                  ],
                ),
              ),
            ),
          ],

          const SizedBox(height: 24),

          // ── 关于 ────────────────────────────────────────────────
          _sectionTitle('关于'),
          const SizedBox(height: 8),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    '${AppConfig.appName} v1.0.0',
                    style: Theme.of(context).textTheme.titleSmall,
                  ),
                  const SizedBox(height: 4),
                  Text(
                    '云端语音识别输入法\n'
                    'ASR: 麟动语音 (Paraformer)\n'
                    'LLM 纠错: OpenAI 兼容接口',
                    style: Theme.of(context).textTheme.bodySmall?.copyWith(
                          color: Theme.of(context).colorScheme.onSurfaceVariant,
                        ),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _sectionTitle(String title) {
    return Text(
      title,
      style: Theme.of(context).textTheme.titleMedium?.copyWith(
            fontWeight: FontWeight.bold,
          ),
    );
  }
}
