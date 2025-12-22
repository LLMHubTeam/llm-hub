# 使用acme.sh获取域名证书
```bash
acme.sh --issue --dns dns_cf -d database.llmhub.com.cn
```
# 进入MySQL应用目录
```bash
cd /opt/1panel/apps/mysql/mysql
```
# 清理旧的SSL目录
```bash
rm -rf ssl/
mkdir -p ssl
```
# acme.sh证书文件路径 (默认安装在~/.acme.sh/)
```bash
ACME_CERT_DIR="$HOME/.acme.sh/database.llmhub.com.cn"
```
# 下载Let's Encrypt根证书
```bash
curl -o /tmp/isrg-root-x1.pem https://letsencrypt.org/certs/isrgrootx1.pem
```
# 构建完整的CA证书链（中间证书 + 根证书）
```bash
cat /root/.acme.sh/database.llmhub.com.cn_ecc/ca.cer /tmp/isrg-root-x1.pem > ./ssl/ca.pem
```
# 复制服务器证书和私钥
```bash
cp /root/.acme.sh/database.llmhub.com.cn_ecc/database.llmhub.com.cn.cer ./ssl/server-cert.pem
cp /root/.acme.sh/database.llmhub.com.cn_ecc/database.llmhub.com.cn.key ./ssl/server-key.pem
```
# 复制客户端证书（可选，如果需要客户端证书认证）
```bash
cp /root/.acme.sh/database.llmhub.com.cn_ecc/database.llmhub.com.cn.cer ./ssl/client-cert.pem
cp /root/.acme.sh/database.llmhub.com.cn_ecc/database.llmhub.com.cn.key ./ssl/client-key.pem
```
# 设置正确的文件权限和所有者
```bash
chown -R 999:999 ssl/
chmod 644 ssl/ca.pem ssl/server-cert.pem ssl/client-cert.pem
chmod 600 ssl/server-key.pem ssl/client-key.pem
```