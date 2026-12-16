<template>
  <svg
    v-if="props.name === 'mcp'"
    :class="sizeClass"
    fill="none"
    viewBox="0 0 24 24"
    stroke="currentColor"
    :stroke-width="strokeWidth"
  >
    <path stroke-linecap="round" stroke-linejoin="round" :d="mcpPath" />
  </svg>
  <component
    v-else
    :is="lucideIcon"
    :class="sizeClass"
    :size="pixelSize"
    :stroke-width="strokeWidth"
    aria-hidden="true"
  />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import {
  Activity, ArrowDown, ArrowLeft, ArrowRight, ArrowRightLeft, ArrowUp, ArrowUpDown,
  BadgeCheck, Ban, Bell, Bird, BookOpen, Box, Brain, Calculator, Calendar,
  ChartColumn, Check, ChevronDown, ChevronLeft, ChevronRight, ChevronUp, ExternalLink,
  ChevronsUpDown, CircleAlert, CircleCheck, CircleDollarSign, CircleHelp,
  CircleUserRound, CircleX, ClipboardList, Clock, Cloud, Copy, Cpu,
  CreditCard, Database, Download, Eye, EyeOff, FileText, Filter, Flame,
  FlaskConical, Gift, Globe, House, Inbox, Info, KeyRound, LayoutGrid,
  Lightbulb, Link, Lock, LogIn, Mail, Menu, MessageCircle, MessageSquare,
  Moon, MoreHorizontal, Pencil, Play, Plus, RefreshCcw, RefreshCw, Search,
  Server, Settings, ShieldCheck, Sparkles, Sun, Terminal, Trash2,
  TrendingUp, TriangleAlert, Trophy, Upload, User, UserPlus, Users, X, Zap,
  type LucideIcon
} from '@lucide/vue'

const props = withDefaults(defineProps<{
  name: IconName
  size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl'
  strokeWidth?: number
}>(), {
  size: 'md',
  strokeWidth: 1.5
})

const lucideIcons = {
  play: Play,
  refresh: RefreshCw,
  edit: Pencil,
  trash: Trash2,
  plus: Plus,
  search: Search,
  more: MoreHorizontal,
  chart: ChartColumn,
  clock: Clock,
  link: Link,
  sync: RefreshCcw,
  chevronDown: ChevronDown,
  chevronRight: ChevronRight,
  chevronLeft: ChevronLeft,
  check: Check,
  x: X,
  eye: Eye,
  eyeOff: EyeOff,
  cog: Settings,
  grid: LayoutGrid,
  chat: MessageSquare,
  lightbulb: Lightbulb,
  arrowRight: ArrowRight,
  arrowLeft: ArrowLeft,
  arrowUp: ArrowUp,
  arrowDown: ArrowDown,
  arrowsUpDown: ArrowUpDown,
  chevronUp: ChevronUp,
  externalLink: ExternalLink,
  checkCircle: CircleCheck,
  xCircle: CircleX,
  exclamationCircle: CircleAlert,
  exclamationTriangle: TriangleAlert,
  trophy: Trophy,
  infoCircle: Info,
  questionCircle: CircleHelp,
  user: User,
  userCircle: CircleUserRound,
  userPlus: UserPlus,
  users: Users,
  document: FileText,
  clipboard: ClipboardList,
  copy: Copy,
  inbox: Inbox,
  download: Download,
  upload: Upload,
  filter: Filter,
  globe: Globe,
  sort: ChevronsUpDown,
  key: KeyRound,
  lock: Lock,
  shield: ShieldCheck,
  menu: Menu,
  calendar: Calendar,
  home: House,
  terminal: Terminal,
  gift: Gift,
  creditCard: CreditCard,
  mail: Mail,
  chartBar: ChartColumn,
  trendingUp: TrendingUp,
  database: Database,
  cube: Box,
  bell: Bell,
  bolt: Zap,
  sparkles: Sparkles,
  cloud: Cloud,
  server: Server,
  sun: Sun,
  moon: Moon,
  book: BookOpen,
  dollar: CircleDollarSign,
  ban: Ban,
  login: LogIn,
  swap: ArrowRightLeft,
  beaker: FlaskConical,
  cpu: Cpu,
  chatBubble: MessageCircle,
  calculator: Calculator,
  fire: Flame,
  badge: BadgeCheck,
  brain: Brain,
  bird: Bird,
  activity: Activity
} satisfies Record<string, LucideIcon>

type IconName = keyof typeof lucideIcons | 'mcp'

const mcpPath = 'M3.98 11.4L11.59 3.79C12.64 2.74 14.34 2.74 15.39 3.79C16.44 4.84 16.44 6.54 15.39 7.59L9.64 13.34M9.72 13.26L15.39 7.59C16.44 6.54 18.14 6.54 19.2 7.59L19.24 7.63C20.29 8.68 20.29 10.39 19.24 11.44L12.35 18.32C12 18.67 12 19.24 12.35 19.59L13.77 21M13.49 5.69L7.86 11.32C6.81 12.37 6.81 14.07 7.86 15.12C8.91 16.17 10.61 16.17 11.67 15.12L17.29 9.49'

const lucideIcon = computed<LucideIcon | undefined>(() =>
  props.name === 'mcp' ? undefined : lucideIcons[props.name as keyof typeof lucideIcons]
)

const pixelSize = computed(() => ({ xs: 12, sm: 16, md: 20, lg: 24, xl: 32 }[props.size]))

const sizeClass = computed(() => ({
  xs: 'h-3 w-3',
  sm: 'h-4 w-4',
  md: 'h-5 w-5',
  lg: 'h-6 w-6',
  xl: 'h-8 w-8'
}[props.size]))

</script>

