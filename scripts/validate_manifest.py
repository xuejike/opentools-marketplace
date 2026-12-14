#!/usr/bin/env python3
"""
插件清单验证脚本
验证提交的 manifest 是否符合规范
"""

import json
import os
import sys
import re
from pathlib import Path
from typing import List, Tuple
from urllib.parse import urlparse


def validate_url(url: str, field_name: str, plugin_name: str) -> List[str]:
    """验证 URL 格式"""
    errors = []
    
    if not url:
        errors.append(f"❌ [{plugin_name}] {field_name} 不能为空")
        return errors
    
    # 检查 URL 格式
    parsed = urlparse(url)
    if not parsed.scheme or not parsed.netloc:
        errors.append(f"❌ [{plugin_name}] {field_name} 不是有效的 URL: {url}")
        return errors
    
    # 检查是否以 .otp 或 .tgz 结尾（download 字段）
    if field_name == 'download':
        if not (url.endswith('.otp') or url.endswith('.tgz')):
            errors.append(f"❌ [{plugin_name}] download URL 必须以 .otp 或 .tgz 结尾: {url}")
    
    # 检查是否可访问（可选，只检查格式）
    if parsed.scheme not in ['http', 'https']:
        errors.append(f"❌ [{plugin_name}] {field_name} 必须使用 http/https: {url}")
    
    return errors


def validate_npm_package(package_name: str, plugin_name: str) -> List[str]:
    """验证 npm 包名格式"""
    errors = []
    
    if not package_name:
        return errors
    
    # npm 包名格式：@scope/name 或 name
    # 简单检查：必须包含字母或数字
    if not re.match(r'^(@[a-z0-9-~][a-z0-9-._~]*\/)?[a-z0-9-~][a-z0-9-._~]*$', package_name):
        errors.append(f"❌ [{plugin_name}] npm 包名格式错误: {package_name}")
    
    return errors


def validate_manifest(manifest_path: Path) -> Tuple[List[str], List[str]]:
    """
    验证单个 manifest 文件
    
    Returns:
        (errors, warnings)
    """
    errors = []
    warnings = []
    
    # 读取 manifest
    try:
        with open(manifest_path, 'r', encoding='utf-8') as f:
            manifest = json.load(f)
    except json.JSONDecodeError as e:
        errors.append(f"❌ JSON 格式错误: {e}")
        return errors, warnings
    
    plugin_name = manifest_path.stem
    plugin_id = manifest.get('id', plugin_name)
    
    # 1. 检查必填字段
    required_fields = ['id', 'name', 'version', 'description', 'author', 'download', 'npm']
    for field in required_fields:
        if field not in manifest:
            errors.append(f"❌ [{plugin_id}] 缺少必填字段: {field}")
    
    # 2. 检查 ID 格式
    plugin_id = manifest.get('id', '')
    if plugin_id and not re.match(r'^[a-z][a-z0-9]*(\.[a-z][a-z0-9]*)+$', plugin_id):
        warnings.append(f"⚠️ [{plugin_id}] 插件 ID 建议使用反向域名格式 (com.xxx.xxx)")
    
    # 3. 检查版本号
    version = manifest.get('version', '')
    if version and not re.match(r'^\d+\.\d+\.\d+(-[\w.]+)?$', version):
        errors.append(f"❌ [{plugin_id}] 版本号格式错误: {version}，应为 x.y.z")
    
    # 4. 检查 download URL
    download_url = manifest.get('download', '')
    if download_url:
        errors.extend(validate_url(download_url, 'download', plugin_id))
    
    # 5. 检查 npm 包名
    npm_package = manifest.get('npm', '')
    if npm_package:
        errors.extend(validate_npm_package(npm_package, plugin_id))
    
    # 6. 检查 homepage URL（可选）
    homepage = manifest.get('homepage', '')
    if homepage:
        errors.extend(validate_url(homepage, 'homepage', plugin_id))
    
    # 7. 检查 permissions
    permissions = manifest.get('permissions', [])
    valid_perms = [
        'db', 'kv', 'net:*', 'clipboard.read', 'clipboard.write', 
        'clipboard.watch', 'timer', 'system.open', 'host.settings', 
        'host.plugins.manage', 'host.data.access', 'host.timer.manage'
    ]
    for perm in permissions:
        # 允许 net:xxx 格式
        if perm.startswith('net:') or perm in valid_perms:
            continue
        warnings.append(f"⚠️ [{plugin_id}] 未知权限: {perm}")
    
    # 8. 检查 tags
    tags = manifest.get('tags', [])
    if not tags:
        warnings.append(f"⚠️ [{plugin_id}] 建议添加 tags 便于分类")
    
    # 9. 检查 license
    if 'license' not in manifest:
        warnings.append(f"⚠️ [{plugin_id}] 建议声明 license")
    
    return errors, warnings


def main():
    """主函数"""
    manifests_dir = Path('manifests')
    
    if not manifests_dir.exists():
        print("❌ manifests 目录不存在")
        sys.exit(1)
    
    # 获取所有 manifest 文件
    manifests = list(manifests_dir.glob('*.json'))
    
    if not manifests:
        print("未找到任何 manifest 文件")
        sys.exit(0)
    
    all_errors = []
    all_warnings = []
    
    print(f"🔍 开始检测 {len(manifests)} 个插件清单...\n")
    
    for manifest_path in manifests:
        print(f"检查: {manifest_path.name}")
        errors, warnings = validate_manifest(manifest_path)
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
        print("\n✅ 插件清单验证通过")
        sys.exit(0)


if __name__ == '__main__':
    main()
