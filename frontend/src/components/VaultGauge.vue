<template>
  <div class="vault-gauge">
    <v-chart :option="chartOption" :autoresize="true" :style="{ height: height, width: '100%' }" />
  </div>
</template>

<script setup>
import { computed } from 'vue'
import VChart from 'vue-echarts'
import { use } from 'echarts/core'
import { GaugeChart } from 'echarts/charts'
import { CanvasRenderer } from 'echarts/renderers'

use([GaugeChart, CanvasRenderer])

const props = defineProps({
  percentage: { type: Number, default: 0 },
  currentAmount: { type: Number, default: 0 },
  totalCapacity: { type: Number, default: 0 },
  height: { type: String, default: '300px' }
})

const formatAmount = (val) => {
  if (val >= 10000) return (val / 10000).toFixed(1) + '万'
  return val.toLocaleString()
}

const chartOption = computed(() => ({
  series: [
    {
      type: 'gauge',
      startAngle: 210,
      endAngle: -30,
      min: 0,
      max: 100,
      splitNumber: 10,
      center: ['50%', '55%'],
      radius: '90%',
      axisLine: {
        lineStyle: {
          width: 20,
          color: [
            [0.6, '#67c23a'],
            [0.8, '#e6a23c'],
            [1, '#f56c6c']
          ]
        }
      },
      pointer: {
        length: '60%',
        width: 6,
        itemStyle: { color: '#d4a843' }
      },
      axisTick: {
        distance: -20,
        length: 6,
        lineStyle: { color: '#546e7a', width: 1 }
      },
      splitLine: {
        distance: -24,
        length: 12,
        lineStyle: { color: '#546e7a', width: 2 }
      },
      axisLabel: {
        color: '#78909c',
        distance: 28,
        fontSize: 11
      },
      detail: {
        valueAnimation: true,
        formatter: (val) => {
          return `{value|${val.toFixed(1)}%}\n{amount|${formatAmount(props.currentAmount)} / ${formatAmount(props.totalCapacity)}}`
        },
        rich: {
          value: {
            fontSize: 28,
            fontWeight: 'bold',
            color: '#d4a843',
            padding: [0, 0, 8, 0]
          },
          amount: {
            fontSize: 13,
            color: '#78909c'
          }
        },
        offsetCenter: [0, '70%']
      },
      data: [{ value: props.percentage }]
    }
  ]
}))
</script>

<style scoped>
.vault-gauge {
  width: 100%;
}
</style>
