# seoaudit

`seoaudit` 是一个开源 SEO 审计工具，提供网站抓取、问题检测与报告导出能力。

## 当前状态

- 项目名称已统一为 `seoaudit`
- 已移除账号模块，可直接使用
- 默认界面语言为中文

## 本地运行（Docker Compose）

```bash
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d --build
```

服务默认地址：

- `http://localhost:9000`

## 运行配置

配置文件：`config`

关键默认项：

- 数据库名：`seoaudit`
- 环境变量前缀：`SEOAUDIT_`
- 默认语言：`zh`

## 许可证

MIT
