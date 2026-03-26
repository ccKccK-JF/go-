<template>
    <div class="dashboard">
        <el-card class="card card-wide">
            <div class="card-title">概览</div>
            <div ref="lineChart" class="chart chart-lg"></div>
        </el-card>
        <div class="grid">
            <el-card class="card">
                <div class="card-title">趋势</div>
                <div ref="Histogram" class="chart chart-md"></div>
            </el-card>
            <el-card class="card">
                <div class="card-title">占比</div>
                <div ref="PieChart" class="chart chart-md"></div>
            </el-card>
        </div>
    </div>
</template>

<script>
import * as echarts from 'echarts'
export default {
    data() {
        return {
            charts: [],
            onResize: null
        }
    },
    mounted() {
        // 折线图
        const lineChart = echarts.init(this.$refs.lineChart)
        this.charts.push(lineChart)
        var optionLineChart = {
            tooltip: {
                trigger: 'axis',
                axisPointer: {
                    type: 'shadow'
                }
            },
            legend: {},
            grid: {
                left: '3%',
                right: '4%',
                bottom: '3%',
                containLabel: true
            },
            xAxis: [
                {
                    type: 'category',
                    data: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun']
                }
            ],
            yAxis: [
                {
                    type: 'value'
                }
            ],
            series: [
                {
                    name: 'Direct',
                    type: 'bar',
                    emphasis: {
                        focus: 'series'
                    },
                    data: [320, 332, 301, 334, 390, 330, 320]
                },
                {
                    name: 'Email',
                    type: 'bar',
                    stack: 'Ad',
                    emphasis: {
                        focus: 'series'
                    },
                    data: [120, 132, 101, 134, 90, 230, 210]
                },
                {
                    name: 'Union Ads',
                    type: 'bar',
                    stack: 'Ad',
                    emphasis: {
                        focus: 'series'
                    },
                    data: [220, 182, 191, 234, 290, 330, 310]
                },
                {
                    name: 'Video Ads',
                    type: 'bar',
                    stack: 'Ad',
                    emphasis: {
                        focus: 'series'
                    },
                    data: [150, 232, 201, 154, 190, 330, 410]
                },
                {
                    name: 'Search Engine',
                    type: 'bar',
                    data: [862, 1018, 964, 1026, 1679, 1600, 1570],
                    emphasis: {
                        focus: 'series'
                    },
                    markLine: {
                        lineStyle: {
                            type: 'dashed'
                        },
                        data: [[{ type: 'min' }, { type: 'max' }]]
                    }
                },
                {
                    name: 'Baidu',
                    type: 'bar',
                    barWidth: 5,
                    stack: 'Search Engine',
                    emphasis: {
                        focus: 'series'
                    },
                    data: [620, 732, 701, 734, 1090, 1130, 1120]
                },
                {
                    name: 'Google',
                    type: 'bar',
                    stack: 'Search Engine',
                    emphasis: {
                        focus: 'series'
                    },
                    data: [120, 132, 101, 134, 290, 230, 220]
                },
                {
                    name: 'Bing',
                    type: 'bar',
                    stack: 'Search Engine',
                    emphasis: {
                        focus: 'series'
                    },
                    data: [60, 72, 71, 74, 190, 130, 110]
                },
                {
                    name: 'Others',
                    type: 'bar',
                    stack: 'Search Engine',
                    emphasis: {
                        focus: 'series'
                    },
                    data: [62, 82, 91, 84, 109, 110, 120]
                }
            ]
        };
        lineChart.setOption(optionLineChart)

        // 柱状图
        const Histogram = echarts.init(this.$refs.Histogram)
        this.charts.push(Histogram)
        var optionHistogram = {
            xAxis: {
                type: 'category',
                data: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun']
            },
            yAxis: {
                type: 'value'
            },
            series: [
                {
                    data: [120, 200, 150, 80, 70, 110, 130],
                    type: 'bar'
                }
            ]
        };
        Histogram.setOption(optionHistogram)

        // 饼状图
        const PieChart = echarts.init(this.$refs.PieChart)
        this.charts.push(PieChart)
        var optionPieChart = {
            tooltip: {
                trigger: 'item'
            },
            legend: {
                top: '5%',
                left: 'center'
            },
            series: [
                {
                    name: 'Access From',
                    type: 'pie',
                    radius: ['40%', '70%'],
                    avoidLabelOverlap: false,
                    label: {
                        show: false,
                        position: 'center'
                    },
                    emphasis: {
                        label: {
                            show: true,
                            fontSize: 40,
                            fontWeight: 'bold'
                        }
                    },
                    labelLine: {
                        show: false
                    },
                    data: [
                        { value: 1048, name: 'Search Engine' },
                        { value: 735, name: 'Direct' },
                        { value: 580, name: 'Email' },
                        { value: 484, name: 'Union Ads' },
                        { value: 300, name: 'Video Ads' }
                    ]
                }
            ]
        };
        PieChart.setOption(optionPieChart)

        this.onResize = () => {
            this.charts.forEach(c => c && c.resize())
        }
        window.addEventListener('resize', this.onResize)
    },
    beforeDestroy() {
        if (this.onResize) window.removeEventListener('resize', this.onResize)
        this.charts.forEach(c => c && c.dispose && c.dispose())
        this.charts = []
    }
};
</script>

<style lang="less" scoped>
.dashboard {
    display: flex;
    flex-direction: column;
    gap: 16px;
    max-width: 1280px;
    margin: 0 auto;
}

.grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 16px;
}

.card {
    position: relative;
}

.card-wide {
    width: 100%;
}

.card-title {
    font-size: 14px;
    font-weight: 800;
    color: rgba(15, 23, 42, 0.78);
    margin-bottom: 10px;
    letter-spacing: 0.2px;
}

.chart {
    width: 100%;
    border-radius: 14px;
    background: radial-gradient(900px 340px at 20% 10%, rgba(37, 99, 235, 0.10), rgba(255, 255, 255, 0) 60%),
        radial-gradient(720px 300px at 80% 20%, rgba(16, 185, 129, 0.08), rgba(255, 255, 255, 0) 55%);
    border: 1px solid rgba(15, 23, 42, 0.06);
}

.chart-lg {
    height: 380px;
}

.chart-md {
    height: 320px;
}

@media (max-width: 1024px) {
    .grid {
        grid-template-columns: 1fr;
    }
}
</style>
