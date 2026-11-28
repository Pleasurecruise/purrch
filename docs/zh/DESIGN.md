# 设计

猫的美术、图层和动效规则，以及设置窗口的样子。

## 角色

- `assets/styles` 里有四个内置形象：分层像素猫 Black（十张姿态 SVG，默认），以及三个精灵角色：月薪猫、Clawd 和 Capoo。
- 所有内置美术都仅供私人使用。不要发布带这些美术的构建，也不要手改。
- 样子可以换（见[猫的样式](#猫的样式)）。换样子不改变行为。

## 姿态文件

- 每个样式文件夹 `assets/styles/<name>/` 里每个姿态一个 SVG，名字和 [BEHAVIORS.md](BEHAVIORS.md#姿态) 一致：`idle.svg`、`press-left.svg`、`press-right.svg`、`scroll-unroll.svg`、`jump-start.svg`、`jump-ing.svg`、`stretch-start.svg`、`stretch-pose-default.svg`、`stretch-pose-ing.svg`、`stretch-end.svg`。
- 所有姿态用视图框 `0 0 50 50`。1 单位是一个像素格，也就是 [BEHAVIORS.md](BEHAVIORS.md) 里所有数值的单位。每个姿态顶部居中放进同一个框（按键和滚动姿态缩放 0.98，跳跃姿态 56/62，伸展链 75/80）。
- 根 `<svg>` 上的 `data-ground` 是脚所在的 y。除了被拎着的时候，view 会让每个姿态的脚落在表面上。
- 只用 MyGo 能画的：路径和基本形状、分组、`use` 和 `symbol`、变换、纯色、线性和径向渐变、描边样式、不透明度、裁剪、蒙版、简单的样式表选择器。
- 不用文字、内嵌图片、图案、标记、滤镜和 SMIL 动画。动作由代码完成。
- 加载时每个 `<g id>` 组成为一层，组与组之间的图形画成小 SVG（[ADR-0001](../adr/0001-layered-svg.md)）；图形可以超出视图框（耳朵、纸条、下垂的身体）。

## 描边

整只猫外面有一个单位的描边。MyGo 没有滤镜，所以：

- 要描边的分组是 `cat-outline` 层，带 `data-outline` 标记。
- 对它里面的每一块图形，加载器另外生成一块描边图形：同样的形状用描边色，填充形状加两个单位宽的描边，描边形状加宽两个单位，直角。等于把形状向外扩一个单位。
- view 先用同样的图层变换画出整只猫的描边，再画所有图形。描边只露在外圈，和滤镜效果一样。
- 描边颜色：毛色 luma 大于 0.5 用黑色，否则用白色。
- 热度和伸懒腰的叠加用单色构建：猫的每个形状都填成一种颜色，没有描边，`cat-outline` 以外的东西（水碗、纸卷）不画。

## 图层约定

[BEHAVIORS.md](BEHAVIORS.md) 里的每种行为移动下面这些图层。代码依赖这些 id。改名或删掉一个，要在同一次改动里改这张表和代码。

| id | 是什么 |
|---|---|
| `cat-content` | 猫的根分组，每个姿态都有 |
| `cat-outline` | 需要描边的所有东西，每个姿态都有 |
| `head`、`head-group` | 头；`head-group` 是 `stretch-pose-default` 里的头、耳朵、胡须和眼睛 |
| `body` | 身体；在 `idle` 里跟随身体视线 |
| `ear-left`、`ear-right` | 耳朵 |
| `eye-left`、`eye-right` | `idle` 里的眼睛 |
| `pupil-left`、`pupil-right` | 瞳孔，各一个分组，绕自己的中心转 |
| `eye-closed` | `idle` 里的闭眼线，睡觉和呼噜时显示 |
| `whiskers` | 胡须 |
| `tail` | 尾巴 |
| `legs` | `idle` 里的前腿 |
| `leg-fl`、`leg-fr`、`leg-rl`、`leg-rr` | 左前、右前、左后、右后腿 |
| `eyes-gaze`、`face-gaze`、`body-gaze` | `idle` 里的视线分组 |
| `breathe` | `idle` 里所有跟着呼吸的部分 |
| `body-grow`、`tail-rise`、`tail-sway` | 身体缩放、尾巴抬起、尾巴摆动的外层分组 |
| `whiskers-flex` | 胡须伸缩的外层分组 |
| `ear-twitch-left`、`ear-twitch-right` | 耳朵的外层分组 |
| `eye-blink-left`、`eye-blink-right` | 眨眼的外层分组 |
| `tongue-layer`、`tongue`、`water-bowl` | 喝水，在 `idle` 里；在 `cat-outline` 之外 |
| `paper-strip`、`paw-a`、`paw-b`、`speed-a`、`speed-b` | 滚动，在 `scroll-unroll` 里 |
| `keyboards` | 按键姿态里爪子下面的键盘；趴在屏幕边时隐藏 |
| `eyes-open`、`eyes-closed` | `stretch-pose-default` 和 `jump-ing` 里的眼睛状态 |
| `seg-0` … `seg-5` | 伸展链的六节身体，在 `stretch-start` 和 `stretch-end` 里 |

- 姿态里不显示的图层就不放。缺的图层就是不画，不算错误。`idle` 必须有上面所有 idle 图层。
- 图层是 `<g id="…">` 分组，从后往前排。
- 每层绕自己的旋转中心转，写在分组的 `data-pivot="x y"` 上，单位是视图框坐标：取部位自然的关节点，没有的就用分组中心。`leg-*`、`tail`、`ear-left`、`ear-right` 必须有。
- 伸展链数据：每节上的 `data-stretch="a b"` 说明它的矩形从哪里开始（完全拉长时 y = a + b·y，由 `stretch-start.svg` 拟合）；腿和尾巴上的 `data-stretch-seg`、`data-stretch-delta` 说明由哪一节带着走、压缩时抬高多少。

## 猫的样式

一个样式是一个带 `style.json` 的文件夹，分两种：

- 分层：十个姿态 SVG，拆成能各自运动的图层。
- 精灵：一张精灵图，一次播放其中一行。

颜色属于样式本身，用户不能改。

### 分层样式

```json
{
  "id": "black",
  "name": "Black",
  "colors": {
    "fur": "#1A1A1A",
    "eyes": "#1A1A1A",
    "eye-white": "#FFFFFF"
  }
}
```

- 颜色槽：`fur`、`eyes`、`eye-white`。SVG 里用 `var(--fur)` 这类引用填色；应用把样式的颜色写在根元素上。样式可以只用其中一部分。
- `--outline` 也由应用设置（[描边](#描边)）。

### 精灵样式

- 精灵样式播放精灵图集的行（8 列，每格 192 × 208；V1 九行，V2 另加 `look-right`、`look-left`）。`style.json` 为 `app/internal/act` 里的每个 act 指定自己的行或帧；缺 act 或帧重复的样式不会加载。
- 每张图集的 idle 行缩放到 `fit` 个单位（默认 44），脚落在地面线上。
- 每个 act 都要显示表达这个 act 的姿态。标准行里没有合适姿态时，样式另加一张 `extra.webp`：每个 act 一行，用 act 命名，列在这张图集的 `rows` 里，按另一张图集（`like`）的比例绘制。它的格子可以更大（`width`、`height`），放得下宽的姿势和头顶的记号，并与那张图集的中线和地面对齐。
- 片段写 `"prop": "own"` 表示帧里自带道具，视图不再叠加。
- 整体运动（下落、跳、挤压、探头）保留，每个 act 再加一点自己的动作。图层运动、着色和蒸汽不适用。
- 月薪猫在 `app/assets/styles/monthly-salary-cat`：两张图集，未注明授权，仅供私人使用。
- Clawd（`clawd`）是一张每个 act 一行的图集，用一套 CC BY 4.0 的像素动画拼成，署名见其 `NOTICE.md`。仅供私人使用。
- Capoo（`capoo`）是一张图集，未注明授权，仅供私人使用。
- Capoo 和月薪猫的 `extra.webp` 由各自的图集生成（CherryIN 生图接口，gpt-image-1），同样仅供私人使用。

### 道具

- 道具在 `assets/props/pixel` 和 `assets/props/flat`，样式用 `"props"` 选一套。view 里的 `actProps` 表规定哪个 act 拿哪个道具、放在哪。
- 道具跟着身体动，淡入淡出。

### 所有样式
- 用户样式：放在用户数据目录的 `styles/<文件夹>/` 里（设置窗口会显示路径）。通过图层约定检查才加载；否则显示哪里有问题，继续用当前样式。id 和内置样式相同的用户样式会替换内置的。

## 扩展美术

扩展需要的美术是 Purrch 自己画的，跟着扩展走，不放在样式里：每个扩展一个 SVG，放在 `app/assets/extensions/`，绘制规则和姿态一样。

- 根元素写明放在哪：`data-pose`（姿态）、`data-anchor`（图层 id），加上 `data-front` 表示画在锚点图层的美术前面，否则在后面。
- 样式加载时，其中的 `<g id>` 分组被嫁接进每个样式的那个图层，所以它们和其他图层一样：有描边、能着色、参与点击判断。没有锚点图层的样式就不提供这个扩展。
- 坐标用锚点图层的坐标：内置样式里是姿态坐标减去 (8, 10)。
- 颜色是扩展自己的、低饱和的，不用毛色。
- `spinosaurus.svg`：`spino-sail` 放在 `idle` 的 `breathe` 最后面，旋转中心在底部 (22.5, 32)。

## 动效规则

数值在 [BEHAVIORS.md](BEHAVIORS.md)。实现时的规则，保证动作不生硬、不违反物理：

- 用 BEHAVIORS 里的缓动。视线每帧移动剩余距离的固定比例。拿起用分段链。不要换成 MyGo 的弹簧预设，手感不一样。
- 任何刷新率手感一样。BEHAVIORS 里的数值是按 60 Hz 每帧算的。我们按经过的时间换算：每帧比例 `k` 变成 `1 − (1 − k)^(dt / 16.7 ms)`；速度和阻尼同样换算。这样 120 Hz 屏幕上只是更顺，不会更快。
- 不瞬移。猫的窗口和每个图层都连续移动。只有菜单里明确的操作（"移到中间"）可以跳位置，而且也要有动画（300 ms 缓动）。
- 打断要衔接。一个动作做到一半开始另一个时，从当前的位置和速度开始，不回到初始姿态。
- 有惯性。拖动、行走、下落的速度会带到下一个动作里再衰减；除了打字按爪（本来就该是干脆的），不会瞬间开始或停住。
- 有重量。落地压扁，起停有缓动，挂着的身体比头慢半拍。换姿态时共用的图层保持原位，换姿态不会让某个部位跳一下。
- 接触。站立和行走时脚贴着表面，不陷进去也不悬空。
- 鼠标距离先截断再用。
- 只在有东西动时请求帧。呼吸这类慢循环可以用 `AnimationFrameRate`。
- `c.Preferences().ReduceMotion` 打开时，保留视线和打字；去掉待机动画、蒸汽、伸展、遮屏动作和闲逛。下落改成短暂淡出、在落点出现。（这是我们加的；记在 [BEHAVIORS.md](BEHAVIORS.md#差异)。）
- 不挡路。点击区域跟着画出来的猫，用户在哪儿操作猫就走开，托盘随时能把它藏起来。

## 行为参数

所有阈值和时间都放在 `behavior` 里的一个 `Tuning` 结构，值就是 [BEHAVIORS.md](BEHAVIORS.md) 里的数值。它们不是用户设置。改其中一个就是差异，要写进 BEHAVIORS。

## 设置窗口

越小越好。日常操作都在右键菜单里；设置窗口只放菜单里放不了的。

一页，没有标签页，没有"高级"：

- 猫的样式：从一排缩略图里选样式
- 开机启动
- 声音：开关和音量
- AI 编程助手：每个 agent 一个开关（装上或移除它的 hook），外加"移除所有 hook"
- 权限：状态和一个修复按钮（macOS 输入监控、Linux `input` 组），只在缺权限时显示

不放进设置的：

- 行为数值（时间、阈值、弹簧）。固定在 `Tuning` 里。
- 每种行为的开关。减少动效跟随系统。
- 设置窗口本身的主题。

样子：

- 固定大小的窗口，宽 420 px，高度正好放下整页，永远不滚动。
- 从上到下：卡片里放大显示当前的猫，一排小的样式色块，然后是分组卡片（通用、权限），每行左边标签、右边控件、细线分隔，最后是用户样式文件夹路径，小号浅色字。
- 用 MyGo 原生控件。跟随浅色/深色模式和 `c.Theme()` 的强调色。
- 颜色、圆角、间距都来自 MyGo 主题。自己的颜色只定义一次并命名。原始颜色值只出现在那里和猫的美术里。
