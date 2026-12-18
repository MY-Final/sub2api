<template>
  <div aria-hidden="true" class="gateway-backdrop pointer-events-none absolute inset-0 overflow-hidden">
    <div class="ribbon" v-for="side in ['left', 'right']" :key="side" :class="side">
      <i v-for="index in 32" :key="index" :style="{ '--line': index }"></i>
    </div>
  </div>
</template>

<style scoped>
.gateway-backdrop {
  background:
    radial-gradient(ellipse at 0 46%, #608dff30, transparent 46%),
    radial-gradient(ellipse at 100% 38%, #a389ff35, transparent 45%),
    linear-gradient(transparent 55%, #859fff10);
}

.ribbon {
  position: absolute;
  top: 48%;
  translate: 0 -50%;
  width: 60%;
  height: min(55vw, 760px);
  mask-image: radial-gradient(ellipse 67% 50% at 0 50%, black 10%, transparent 100%);
}

.left {
  left: 0;
  color: #4276f6;
}

.right {
  right: 0;
  color: #8865ff;
  transform: scale(-1, -1);
}

.ribbon i {
  position: absolute;
  width: 145%;
  height: 100%;
  left: -26%;
  top: calc(3% + var(--line) * 1.2%);
  transform: rotate(calc(38deg - var(--line) * 1.65deg));
  border: 1px solid currentColor;
  border-radius: 50%;
  opacity: 0.19;
}

@media (max-width: 768px) {
  .ribbon { opacity: 0.35; }
}
</style>
