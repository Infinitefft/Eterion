# ImagePreview

通用图片预览，接收 `src`、`alt`、可选的 `label` 和一个支持 ref/事件透传的触发元素。与生成式 UI 的节点类型无关。

```tsx
<ImagePreview src={url} alt={alt} label={label}>
  <button type='button' aria-label={`查看大图：${label}`}>
    <img src={url} alt={alt} />
  </button>
</ImagePreview>
```

- Radix Dialog 负责遮罩弹层、焦点约束、Esc 关闭及关闭后的焦点恢复。预览通过 Portal 放在页面顶层。
- react-zoom-pan-pinch 负责电脑滚轮、触控板、手机双指缩放及拖动边界。初始按原比例适配屏幕，允许 1–4 倍缩放；关闭后内容卸载，重新打开复位。
- 右上角只有下载和关闭。键盘聚焦图片区域后支持加减键缩放、方向键移动。手势仅作用于预览区域，不改变页面缩放。
- 下载通过 fetch 获取原始图片字节，再使用临时 Blob URL 触发浏览器下载；不经 canvas，避免把图片重编码。关闭预览会取消未完成的请求；临时 URL 延迟释放。
- 图片源不允许跨域读取时，显示失败提示和安全的 HTTP(S)/站内原图入口。
- Android/iOS WebView 的实际文件保存需要宿主接管下载或接入原生保存能力。本组件未实现 App 桥接；手机手势与安全区仍需在最终宿主中真机验证。
