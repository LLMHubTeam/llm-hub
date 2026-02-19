// fix_oidc_usernames.go
//
// 此脚本用于修复已注册的 oidc_* 用户的用户名。
// 对于有 DisplayName 的 oidc_* 用户，将 Username 更新为 DisplayName。
//
// 使用方法：
//   在数据库中执行以下 SQL 即可修复（推荐方式）：
//
//   -- 查看需要修复的用户（预览）
//   SELECT id, username, display_name, oidc_id
//   FROM users
//   WHERE username LIKE 'oidc_%'
//     AND display_name != ''
//     AND display_name != 'OIDC User';
//
//   -- 确认无误后执行修复
//   UPDATE users
//   SET username = display_name
//   WHERE username LIKE 'oidc_%'
//     AND display_name != ''
//     AND display_name != 'OIDC User'
//     AND display_name NOT IN (SELECT u2.username FROM (SELECT username FROM users) u2);
//
// 注意：
//   - 上面的 SQL 会跳过 display_name 已被其他用户占用的情况（防止冲突）
//   - 执行前请先用 SELECT 预览确认

package main
