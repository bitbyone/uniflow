// The icons the app uses, bundled from Font Awesome Free (solid), so that
// the UI works without reaching a CDN. Add one here to use it in <wa-icon>.
import { registerIconLibrary } from '@awesome.me/webawesome'

import server from '@fortawesome/fontawesome-free/svgs/solid/server.svg?raw'
import folderOpen from '@fortawesome/fontawesome-free/svgs/solid/folder-open.svg?raw'
import robot from '@fortawesome/fontawesome-free/svgs/solid/robot.svg?raw'
import gear from '@fortawesome/fontawesome-free/svgs/solid/gear.svg?raw'
import sun from '@fortawesome/fontawesome-free/svgs/solid/sun.svg?raw'
import moon from '@fortawesome/fontawesome-free/svgs/solid/moon.svg?raw'
import circleHalfStroke from '@fortawesome/fontawesome-free/svgs/solid/circle-half-stroke.svg?raw'
import bug from '@fortawesome/fontawesome-free/svgs/solid/bug.svg?raw'
import plus from '@fortawesome/fontawesome-free/svgs/solid/plus.svg?raw'
import check from '@fortawesome/fontawesome-free/svgs/solid/check.svg?raw'
import xmark from '@fortawesome/fontawesome-free/svgs/solid/xmark.svg?raw'
import paperPlane from '@fortawesome/fontawesome-free/svgs/solid/paper-plane.svg?raw'
import arrowLeft from '@fortawesome/fontawesome-free/svgs/solid/arrow-left.svg?raw'
import arrowRight from '@fortawesome/fontawesome-free/svgs/solid/arrow-right.svg?raw'
import terminal from '@fortawesome/fontawesome-free/svgs/solid/terminal.svg?raw'
import pen from '@fortawesome/fontawesome-free/svgs/solid/pen.svg?raw'
import trash from '@fortawesome/fontawesome-free/svgs/solid/trash.svg?raw'
import circleCheck from '@fortawesome/fontawesome-free/svgs/solid/circle-check.svg?raw'
import triangleExclamation from '@fortawesome/fontawesome-free/svgs/solid/triangle-exclamation.svg?raw'
import hourglassHalf from '@fortawesome/fontawesome-free/svgs/solid/hourglass-half.svg?raw'
import rotate from '@fortawesome/fontawesome-free/svgs/solid/rotate.svg?raw'
import industry from '@fortawesome/fontawesome-free/svgs/solid/industry.svg?raw'
import user from '@fortawesome/fontawesome-free/svgs/solid/user.svg?raw'
import cubes from '@fortawesome/fontawesome-free/svgs/solid/cubes.svg?raw'
import arrowUpRightFromSquare from '@fortawesome/fontawesome-free/svgs/solid/arrow-up-right-from-square.svg?raw'
import circleQuestion from '@fortawesome/fontawesome-free/svgs/solid/circle-question.svg?raw'
import key from '@fortawesome/fontawesome-free/svgs/solid/key.svg?raw'
import clipboardList from '@fortawesome/fontawesome-free/svgs/solid/clipboard-list.svg?raw'
import gauge from '@fortawesome/fontawesome-free/svgs/solid/gauge.svg?raw'
import users from '@fortawesome/fontawesome-free/svgs/solid/users.svg?raw'
import codeBranch from '@fortawesome/fontawesome-free/svgs/solid/code-branch.svg?raw'
import crown from '@fortawesome/fontawesome-free/svgs/solid/crown.svg?raw'
import book from '@fortawesome/fontawesome-free/svgs/solid/book.svg?raw'
import wandMagicSparkles from '@fortawesome/fontawesome-free/svgs/solid/wand-magic-sparkles.svg?raw'
import gripVertical from '@fortawesome/fontawesome-free/svgs/solid/grip-vertical.svg?raw'
import globe from '@fortawesome/fontawesome-free/svgs/solid/globe.svg?raw'
import eye from '@fortawesome/fontawesome-free/svgs/solid/eye.svg?raw'
import plug from '@fortawesome/fontawesome-free/svgs/solid/plug.svg?raw'
import chevronUp from '@fortawesome/fontawesome-free/svgs/solid/chevron-up.svg?raw'
import chevronDown from '@fortawesome/fontawesome-free/svgs/solid/chevron-down.svg?raw'
import chevronLeft from '@fortawesome/fontawesome-free/svgs/solid/chevron-left.svg?raw'
import thumbtack from '@fortawesome/fontawesome-free/svgs/solid/thumbtack.svg?raw'
import chevronRight from '@fortawesome/fontawesome-free/svgs/solid/chevron-right.svg?raw'
import magnifyingGlass from '@fortawesome/fontawesome-free/svgs/solid/magnifying-glass.svg?raw'
import ellipsis from '@fortawesome/fontawesome-free/svgs/solid/ellipsis.svg?raw'
import bolt from '@fortawesome/fontawesome-free/svgs/solid/bolt.svg?raw'
import message from '@fortawesome/fontawesome-free/svgs/solid/message.svg?raw'
import commentDots from '@fortawesome/fontawesome-free/svgs/solid/comment-dots.svg?raw'
import coins from '@fortawesome/fontawesome-free/svgs/solid/coins.svg?raw'
import folder from '@fortawesome/fontawesome-free/svgs/solid/folder.svg?raw'
import bars from '@fortawesome/fontawesome-free/svgs/solid/bars.svg?raw'
import alignLeft from '@fortawesome/fontawesome-free/svgs/solid/align-left.svg?raw'
import comments from '@fortawesome/fontawesome-free/svgs/solid/comments.svg?raw'
import layerGroup from '@fortawesome/fontawesome-free/svgs/solid/layer-group.svg?raw'
import eyeSlash from '@fortawesome/fontawesome-free/svgs/solid/eye-slash.svg?raw'
import clone from '@fortawesome/fontawesome-free/svgs/solid/clone.svg?raw'
import building from '@fortawesome/fontawesome-free/svgs/solid/building.svg?raw'
import rightLeft from '@fortawesome/fontawesome-free/svgs/solid/right-left.svg?raw'
import arrowUp from '@fortawesome/fontawesome-free/svgs/solid/arrow-up.svg?raw'
import arrowDown from '@fortawesome/fontawesome-free/svgs/solid/arrow-down.svg?raw'
import objectUngroup from '@fortawesome/fontawesome-free/svgs/solid/object-ungroup.svg?raw'
import cube from '@fortawesome/fontawesome-free/svgs/solid/cube.svg?raw'
import screwdriverWrench from '@fortawesome/fontawesome-free/svgs/solid/screwdriver-wrench.svg?raw'
import arrowRotateLeft from '@fortawesome/fontawesome-free/svgs/solid/arrow-rotate-left.svg?raw'
import paperclip from '@fortawesome/fontawesome-free/svgs/solid/paperclip.svg?raw'
import slack from '@fortawesome/fontawesome-free/svgs/brands/slack.svg?raw'

const icons: Record<string, string> = {
  'server': server,
  'folder-open': folderOpen,
  'robot': robot,
  'paperclip': paperclip,
  'gear': gear,
  'sun': sun,
  'moon': moon,
  'circle-half-stroke': circleHalfStroke,
  'bug': bug,
  'plus': plus,
  'check': check,
  'xmark': xmark,
  'paper-plane': paperPlane,
  'arrow-left': arrowLeft,
  'arrow-right': arrowRight,
  'terminal': terminal,
  'pen': pen,
  'trash': trash,
  'circle-check': circleCheck,
  'triangle-exclamation': triangleExclamation,
  'hourglass-half': hourglassHalf,
  'rotate': rotate,
  'industry': industry,
  'user': user,
  'cubes': cubes,
  'arrow-up-right-from-square': arrowUpRightFromSquare,
  'circle-question': circleQuestion,
  'key': key,
  'gauge': gauge,
  'clipboard-list': clipboardList,
  'users': users,
  'code-branch': codeBranch,
  'crown': crown,
  'book': book,
  'wand-magic-sparkles': wandMagicSparkles,
  'grip-vertical': gripVertical,
  'globe': globe,
  'eye': eye,
  'plug': plug,
  'slack': slack,
  'chevron-up': chevronUp,
  'chevron-down': chevronDown,
  'chevron-left': chevronLeft,
  'chevron-right': chevronRight,
  'thumbtack': thumbtack,
  'magnifying-glass': magnifyingGlass,
  'ellipsis': ellipsis,
  'bolt': bolt,
  message,
  'comment-dots': commentDots,
  'coins': coins,
  'folder': folder,
  'bars': bars,
  'align-left': alignLeft,
  comments,
  'layer-group': layerGroup,
  'eye-slash': eyeSlash,
  'clone': clone,
  'building': building,
  'right-left': rightLeft,
  'arrow-up': arrowUp,
  'arrow-down': arrowDown,
  'object-ungroup': objectUngroup,
  'cube': cube,
  'screwdriver-wrench': screwdriverWrench,
  'arrow-rotate-left': arrowRotateLeft,
}

export function registerIcons() {
  registerIconLibrary('default', {
    resolver: (name) => `data:image/svg+xml,${encodeURIComponent(icons[name] ?? icons['circle-question'])}`,
    mutator: (svg) => svg.setAttribute('fill', 'currentColor'),
  })
}
