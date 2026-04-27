import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../services/permission_service.dart';

class PermissionCard extends StatelessWidget {
  const PermissionCard({super.key});

  @override
  Widget build(BuildContext context) {
    final permService = context.watch<PermissionService>();
    final granted = permService.microphoneGranted;
    final theme = Theme.of(context);

    return Card(
      child: ListTile(
        leading: Icon(
          Icons.mic,
          color: granted
              ? theme.colorScheme.primary
              : theme.colorScheme.error,
        ),
        title: const Text('麦克风权限'),
        subtitle: Text(granted ? '已授权' : '未授权'),
        trailing: granted
            ? Icon(Icons.check_circle, color: theme.colorScheme.primary)
            : FilledButton.tonal(
                onPressed: () async {
                  await permService.requestMicrophonePermission();
                },
                child: const Text('授权'),
              ),
      ),
    );
  }
}
