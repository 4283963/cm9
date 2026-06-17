<template>
  <div class="trend-chart">
    <v-chart :option="chartOption" :autoresize="true" style="height: 300px; width: 100%" />
  </div>
</template>

<script setup>
import { computed } from 'vue'
import VChart from 'vue-echarts'
import { use } from 'echarts/core'
import { LineChart } from 'echarts/charts'
import { GridComponent, TooltipComponent, LegendComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'

use([LineChart, GridComponent, TooltipComponent, LegendComponent, CanvasRenderer])

const props = defineProps({
  dates: { type: Array, default: () => [] },
  inAmounts: { type: Array, default: () => [] },
  outAmounts: { type: Array, default: () => [] },
  vaultRates: { type: Array, default: () => [] }
})

const chartOption = computed(() => ({
  tooltip: {
    trigger: 'axis',
    backgroundColor: 'rgba(26,35,50,0.9)',
    borderColor: '#2a3a4e',
    textStyle: { color: '#b0bec5' }
  },
  legend: {
    data: ['调入金额', '调出金额', '库容率'],
    textStyle: { color: '#78909c' },
    top: 0
  },
  grid: {
    left: '3%',
    right: '4%',
    bottom: '3%',
    top: 40,
    containLabel: true
  },
  xAxis: {
    type: 'category',
    data: props.dates,
    axisLine: { lineStyle: { color: '#2a3a4e' } },
    axisLabel: { color: '#78909c' }
  },
  yAxis: [
    {
      type: 'value',
      name: '金额(万)',
      nameTextStyle: { color: '#78909c' },
      axisLine: { lineStyle: { color: '#2a3a4e' } },
      axisLabel: { color: '#78909c' },
      splitLine: { lineStyle: { color: '#1e2a3a' } }
    },
    {
      type: 'value',
      name: '库容率(%)',
      nameTextStyle: { color: '#78909c' },
      axisLine: { lineStyle: { color: '#2a3a4e' } },
      axisLabel: { color: '#78909c', formatter: '{value}%' },
      splitLine: { show: false },
      min: 0,
      max: 100
    }
  ],
  series: [
    {
      name: '调入金额',
      type: 'line',
      data: props.inAmounts,
      smooth: true,
      itemStyle: { color: '#67c23a' },
      lineStyle: { width: 2 },
      areaStyle: { color: 'rgba(103,194,58,0.1)' }
    },
    {
      name: '调出金额',
      type: 'line',
      data: props.outAmounts,
      smooth: true,
      itemStyle: { color: '#f56c6c' },
      lineStyle: { width: 2 },
      areaStyle: { color: 'rgba(245,108,108,0.1)' }
    },
    {
      name: '库容率',
      type: 'line',
      yAxisIndex: 1,
      data: props.vaultRates,
      smooth: true,
      itemStyle: { color: '#d4a843' },
      lineStyle: { width: 2, type: 'dashed' }
    }
  ]
}))
</script>

<style scoped>
.trend-chart {
  width: 100%;
}
</style>
