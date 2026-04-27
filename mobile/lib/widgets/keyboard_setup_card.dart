import 'dart:io';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../services/keyboard_service.dart';

class KeyboardSetupCard extends StatelessWidget {
  const KeyboardSetupCard({super.key});

  @override
  Widget build(BuildContext context) {
    final kbService = context.watch<KeyboardService>();
    final enabled = kbService.keyboardEnabled;
    final theme = Theme.of(context);

    return Card(
      child: ListTile(
        leading: Icon(
          Icons.keyboard,
          color: enabled
              ? theme.colorScheme.primary
              : theme.colorScheme.error,
        ),
        title: const Text('键盘服务'),
        subtitle: Text(enabled ? '已启用' : '未启用'),
        trailing: enabled
            ? Icon(Icons.check_circle, color: theme.colorScheme.primary)
            : FilledButton.tonal(
                onPressed: () async {
                  if (Platform.isIOS) {
                    _showIOSKeyboardGuide(context, kbService);
                  } else {
                    await kbService.openKeyboardSettings();
                  }
                },
                child: const Text('去开启'),
              ),
      ),
    );
  }

  void _showIOSKeyboardGuide(BuildContext context, KeyboardService kbService) {
    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('开启键盘'),
        content: const Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('请按以下步骤操作：'),
            SizedBox(height: 8),
            Text('1. 前往 设置 → 通用 → 键盘'),
            Text('2. 点击「键盘」→「添加新键盘」'),
            Text('3. 选择 Voicemore'),
            Text('4. 点击 Voicemore → 开启「允许完全访问」'),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('取消'),
          ),
          FilledButton(
            onPressed: () async {
              Navigator.pop(ctx);
              await kbService.openKeyboardSettings();
              await kbService.markKeyboardSetupDone();
            },
            child: const Text('前往设置'),
          ),
        ],
      ),
    );
  }
}
