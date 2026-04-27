import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../services/permission_service.dart';
import '../services/keyboard_service.dart';
import '../widgets/permission_card.dart';
import '../widgets/keyboard_setup_card.dart';
import '../widgets/server_status_card.dart';
import 'settings_screen.dart';

class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key});

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> with WidgetsBindingObserver {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _initServices();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) {
      // Re-check permissions and keyboard status when returning to app
      _refreshStatus();
    }
  }

  Future<void> _initServices() async {
    final permService = context.read<PermissionService>();
    final kbService = context.read<KeyboardService>();
    await permService.checkMicrophonePermission();
    await kbService.init();
  }

  Future<void> _refreshStatus() async {
    final permService = context.read<PermissionService>();
    final kbService = context.read<KeyboardService>();
    await permService.checkMicrophonePermission();
    await kbService.checkKeyboardEnabled();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Voicemore'),
        centerTitle: true,
        actions: [
          IconButton(
            icon: const Icon(Icons.settings),
            onPressed: () {
              Navigator.push(
                context,
                MaterialPageRoute(builder: (_) => const SettingsScreen()),
              );
            },
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _refreshStatus,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            // App header
            _buildHeader(context),
            const SizedBox(height: 24),

            // Status cards
            Text(
              '设置状态',
              style: Theme.of(context).textTheme.titleMedium?.copyWith(
                    fontWeight: FontWeight.bold,
                  ),
            ),
            const SizedBox(height: 12),

            const PermissionCard(),
            const SizedBox(height: 12),

            const KeyboardSetupCard(),
            const SizedBox(height: 12),

            const ServerStatusCard(),
            const SizedBox(height: 24),

            // Usage hint
            _buildUsageHint(context),
          ],
        ),
      ),
    );
  }

  Widget _buildHeader(BuildContext context) {
    final theme = Theme.of(context);
    return Column(
      children: [
        Icon(
          Icons.mic,
          size: 64,
          color: theme.colorScheme.primary,
        ),
        const SizedBox(height: 8),
        Text(
          '语音输入法',
          style: theme.textTheme.headlineSmall?.copyWith(
            fontWeight: FontWeight.bold,
          ),
        ),
        const SizedBox(height: 4),
        Text(
          '按住录音，松开识别，文字直接上屏',
          style: theme.textTheme.bodyMedium?.copyWith(
            color: theme.colorScheme.onSurfaceVariant,
          ),
        ),
      ],
    );
  }

  Widget _buildUsageHint(BuildContext context) {
    final theme = Theme.of(context);
    return Card(
      color: theme.colorScheme.tertiaryContainer,
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(Icons.lightbulb_outline,
                    color: theme.colorScheme.onTertiaryContainer),
                const SizedBox(width: 8),
                Text(
                  '使用方法',
                  style: theme.textTheme.titleSmall?.copyWith(
                    color: theme.colorScheme.onTertiaryContainer,
                    fontWeight: FontWeight.bold,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 8),
            Text(
              '1. 确保以上三项状态都为 ✅\n'
              '2. 在任意 App 的输入框中切换到 Voicemore 键盘\n'
              '3. 按住麦克风按钮说话\n'
              '4. 松开按钮，识别结果自动上屏',
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.onTertiaryContainer,
              ),
            ),
          ],
        ),
      ),
    );
  }
}
