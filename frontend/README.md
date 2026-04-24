# 无线电数据查询服务前端

基于 `Vue 3 + TypeScript + Vite` 实现的无线电数据查询服务网站前端原型，面向无线电管理机构、相关单位与个人用户。

## 技术栈

- Vue 3
- TypeScript
- Vue Router
- Pinia
- Element Plus
- Tailwind CSS

## 已实现功能

- 登录页（无注册入口，账号由管理员下发）
- 主功能框架页
  - 顶部：系统标题与 Logo、用户信息与头像
  - 左侧：功能导航栏
  - 中间：主功能区
  - 底部：关于信息
- 仪表盘
  - 欢迎信息
  - 查询历史列表（支持点击跳转并复用参数）
  - 快速智能检索输入框（发送后跳转智能检索）
- 频率检索
  - 法规版本多选
  - 分区多选（可选项随版本联动）
  - 按频率区间检索（支持 kHz/MHz/GHz 输入）
  - 底层统一按 Hz 调用 API
  - 结果按版本分区分列展示
  - 脚注编号可点击查看内容
  - 结果区域支持横向/纵向滚动
  - 预留其他子功能页签
- 文档检索
  - 标题检索 / 全文检索
  - 结果列表点击后新页打开，无法预览时下载
- 智能检索
  - Chat 风格对话界面（MVP）
- 报告生成
  - 占位页（按需求暂留）
- 个人用户管理
  - 基础信息展示

## API 设计

Swagger(OpenAPI 3.0) 文档：

- `docs/swagger.yaml`

## 启动方式

```bash
npm install
npm run dev
```

## 构建

```bash
npm run build
```

## 演示账号（Mock）

- `inspector01 / radio123`
- `agency_demo / agency123`

## 目录结构（核心）

```text
src/
  components/
  layouts/
  router/
  services/
  stores/
  types/
  utils/
  views/
docs/
  swagger.yaml
```
