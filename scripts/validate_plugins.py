#!/usr/bin/env python3
"""
插件规范检测脚本
检测提交的插件是否符合市场规范
"""

import json
import os
import sys
import re
from pathlib import Path
from typing import List, Tuple


def validate_plugin(plugin_dir: Path) -> Tuple[List[str], List[str]]:
    """
    验证单个插件的规范性
    
    Returns:
        (errors, warnings)
    """
    errors = []
    warnings = []
    plugin_name = plugin_dir.name
    
    # 1. 检查 plugin.json 是否存在
    plugin_json = plugin_dir / 'plugin.json'
    if not plugin_json.exists():
        errors.append(f"❌ [{plugin_name}] 缺少 plugin.json")
        return errors, warnings
    
    # 2. 解析 plugin.json
    try:
        with open(plugin_json, 'r', encoding='utf-8') as f:
            plugin = json.load(f)
    except json.JSONDecodeError as e:
        errors.append(f"❌ [{plugin_name}] plugin.json 格式错误: {e}")
        return errors, warnings
    
    # 3. 检查必填字段
    required_fields = ['id', 'name', 'version', 'apiVersion', 'main']
    for field in required_fields:
        if field not in plugin:
            errors.append(f"❌ [{plugin_name}] 缺少必填字段: {field}")
    
    # 4. 检查 ID 格式（反向域名格式）
    plugin_id = plugin.get('id', '')
    if plugin_id and not plugin_id.startswith('com.'):
        warnings.append(f"⚠️ [{plugin_name}] 插件 ID 建议使用反向域名格式 (com.xxx.xxx)")
    
    # 5. 检查版本号格式（语义化版本）
    version = plugin.get('version', '')
    if version:
        if not re.match(r'^\d+\.\d+\.\d+(-[\w.]+)?$', version):
            errors.append(f"❌ [{plugin_name}] 版本号格式错误: {version}，应为 x.y.z")
    
    # 6. 检查 main 字段
    main_file = plugin.get('main', '')
    if main_file:
        wasm_path = plugin_dir / main_file
        if not wasm_path.exists():
            errors.append(f"❌ [{plugin_name}] 主文件不存在: {main_file}")
    
    # 7. 检查 features
    features = plugin.get('features', [])
    if not features:
        warnings.append(f"⚠️ [{plugin_name}] 未声明任何功能 (features)")
    
    for i, feature in enumerate(features):
        if 'code' not in feature:
            errors.append(f"❌ [{plugin_name}] feature[{i}] 缺少 code 字段")
        if 'explain' not in feature:
            warnings.append(f"⚠️ [{plugin_name}] feature[{i}] 缺少 explain 说明")
        
        # 检查 cmds
        cmds = feature.get('cmds', [])
        for j, cmd in enumerate(cmds):
            if 'type' not in cmd:
                errors.append(f"❌ [{plugin_name}] feature[{i}].cmds[{j}] 缺少 type")
            if 'match' not in cmd:
                errors.append(f"❌ [{plugin_name}] feature[{i}].cmds[{j}] 缺少 match")
            if 'label' not in cmd:
                errors.append(f"❌ [{plugin_name}] feature[{i}].cmds[{j}] 缺少 label")
        
        # 检查 UI 配置
        ui = feature.get('ui', {})
        if ui:
            mode = ui.get('mode', '')
            if mode == 'dsl':
                if 'templates' not in ui:
                    errors.append(f"❌ [{plugin_name}] DSL 模式需要 templates 字段")
                else:
                    for tpl in ui.get('templates', []):
                        tpl_path = plugin_dir / tpl
                        if not tpl_path.exists():
                            errors.append(f"❌ [{plugin_name}] 模板文件不存在: {tpl}")
    
    # 8. 检查 permissions
    permissions = plugin.get('permissions', [])
    valid_perms = ['db', 'kv', 'net:*', 'net:', 'clipboard.read', 'clipboard.write', 
                   'clipboard.watch', 'timer', 'system.open', 'host.settings', 
                   'host.plugins.manage', 'host.data.access', 'host.timer.manage',
                   'fs:', 'host.dev.']
    for perm in permissions:
        if not any(perm.startswith(p) or perm == p for p in valid_perms):
            warnings.append(f"⚠️ [{plugin_name}] 未知权限: {perm}")
    
    # 9. 检查是否有 README
    if not (plugin_dir / 'README.md').exists():
        warnings.append(f"⚠️ [{plugin_name}] 建议添加 README.md")
    
    return errors, warnings


def main():
    """主函数"""
    plugins_dir = Path('plugins')
    
    if not plugins_dir.exists():
        print("❌ plugins 目录不存在")
        sys.exit(1)
    
    # 获取所有插件
    plugins = [d for d in plugins_dir.iterdir() if d.is_dir() and not d.name.startswith('.')]
    
    if not plugins:
        print("未找到任何插件")
        sys.exit(0)
    
    all_errors = []
    all_warnings = []
    
    print(f"🔍 开始检测 {len(plugins)} 个插件...\n")
    
    for plugin_dir in plugins:
        print(f"检查插件: {plugin_dir.name}")
        errors, warnings = validate_plugin(plugin_dir)
        all_errors.extend(errors)
        all_warnings.extend(warnings)
        
        if not errors and not warnings:
            print(f"  ✓ 检查通过\n")
        else:
            print()
    
    # 输出结果
    print("="*50)
    print("检测结果汇总")
    print("="*50)
    
    if all_errors:
        print(f"\n❌ 错误 ({len(all_errors)}):")
        for e in all_errors:
            print(f"  {e}")
    
    if all_warnings:
        print(f"\n⚠️ 警告 ({len(all_warnings)}):")
        for w in all_warnings:
            print(f"  {w}")
    
    if not all_errors and not all_warnings:
        print("\n✅ 所有检查通过！")
    
    if all_errors:
        print("\n❌ 存在错误，请修复后再提交")
        sys.exit(1)
    else:
        print("\n✅ 插件规范检测通过")
        sys.exit(0)


if __name__ == '__main__':
    main()
