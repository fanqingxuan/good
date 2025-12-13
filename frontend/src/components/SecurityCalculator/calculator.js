// 安防监控计算器 - 计算逻辑

// 分辨率对应的码率基准 (Mbps, H.264编码, 30fps)
export const resolutionBitrates = {
  1: { name: '720P', bitrate: 2.0 },
  2: { name: '1080P', bitrate: 4.0 },
  3: { name: '2K', bitrate: 6.0 },
  4: { name: '4K', bitrate: 12.0 },
  5: { name: '8MP', bitrate: 16.0 },
  6: { name: '12MP', bitrate: 20.0 }
}

// 编码格式的压缩率
export const codecCompression = {
  1: { name: 'H.264', factor: 1.0 },
  2: { name: 'H.265', factor: 0.6 },
  3: { name: 'H.265+', factor: 0.4 },
  4: { name: 'AV1', factor: 0.35 }
}

// 存储相关常量
const STORAGE_CONSTANTS = {
  HDD_CAPACITY_OPTIONS_GB: [4096, 8192, 10240, 12288, 14336, 16384],
  HDD_REDUNDANCY: 0.9,
  MOTION_SAVING: 0.5,
  AUDIO_INCREASE: 1.1,
  BASE_FPS: 30,
  SECONDS_PER_HOUR: 3600,
  HOURS_PER_DAY: 24,
  BITS_PER_BYTE: 8,
  BYTES_PER_MB: 1024
}

// NVR档位选项
const NVR_CHANNEL_OPTIONS = [16, 32, 64, 128]

// 光纤配置
const FIBER_CONFIG = {
  THRESHOLD: 16,
  LENGTH_PER_16_CAMERAS: 200,
  ITEMS: [
    { id: 'fiberCable', name: '光纤线缆', unit: '米', defaultQty: 200 },
    { id: 'fiberBox', name: '光纤熔接盒', unit: '只', defaultQty: 2 },
    { id: 'fiberFlange', name: '光纤法兰', unit: '只', defaultQty: 4 },
    { id: 'fiberPigtail', name: '尾纤', unit: '条', defaultQty: 4 },
    { id: 'fiberPatch', name: '光纤跳线', unit: '条', defaultQty: 4 }
  ]
}

// 网线每路长度
const CABLE_LENGTH_PER_CAMERA = 60

/**
 * 计算存储需求
 */
export function calculateStorage(params) {
  const {
    cameraCount,
    resolutionId,
    fps,
    days,
    codecId,
    isMotionRecording,
    isContinuousRecording,
    isAudioRecording
  } = params

  const baseBitrate = resolutionBitrates[resolutionId].bitrate
  const fpsFactor = fps / STORAGE_CONSTANTS.BASE_FPS
  const compressionFactor = codecCompression[codecId].factor
  const motionFactor = isContinuousRecording ? 1.0 : (isMotionRecording ? STORAGE_CONSTANTS.MOTION_SAVING : 1.0)
  const audioFactor = isAudioRecording ? STORAGE_CONSTANTS.AUDIO_INCREASE : 1.0

  const cameraBitrate = baseBitrate * fpsFactor * compressionFactor * audioFactor
  const { SECONDS_PER_HOUR, HOURS_PER_DAY, BITS_PER_BYTE, BYTES_PER_MB } = STORAGE_CONSTANTS
  const storagePerCameraPerDay = (cameraBitrate * SECONDS_PER_HOUR * HOURS_PER_DAY) / (BITS_PER_BYTE * BYTES_PER_MB)
  const adjustedStoragePerCameraPerDay = storagePerCameraPerDay * motionFactor
  const totalStorageGB = adjustedStoragePerCameraPerDay * cameraCount * days
  const totalBandwidth = cameraBitrate * cameraCount

  return {
    totalStorageGB,
    storagePerCameraPerDay: adjustedStoragePerCameraPerDay,
    totalBandwidth,
    cameraBitrate
  }
}

/**
 * 选择最优硬盘方案
 */
export function selectHddPlan(totalStorageGB) {
  const { HDD_CAPACITY_OPTIONS_GB, HDD_REDUNDANCY } = STORAGE_CONSTANTS
  let best = {
    sizeGB: 4096,
    count: Math.ceil(totalStorageGB / (4096 * HDD_REDUNDANCY))
  }

  HDD_CAPACITY_OPTIONS_GB.forEach(sizeGB => {
    const count = Math.ceil(totalStorageGB / (sizeGB * HDD_REDUNDANCY))
    if (count < best.count || (count === best.count && sizeGB < best.sizeGB)) {
      best = { sizeGB, count }
    }
  })

  return {
    sizeGB: best.sizeGB,
    sizeTB: best.sizeGB / 1024,
    count: Math.max(best.count, 1)
  }
}

/**
 * 选择NVR档位
 */
export function selectNvrChannel(cameraCount) {
  const found = NVR_CHANNEL_OPTIONS.find(ch => ch >= cameraCount)
  return found || `${cameraCount}+`
}

/**
 * 根据分辨率获取摄像机规格编码
 */
export function getCameraSpecCode(resolutionId) {
  const id = parseInt(resolutionId)
  if (id <= 2) return '1080p'
  if (id === 3) return '2k'
  return '4k'
}

/**
 * 根据NVR路数获取规格编码
 */
export function getNvrSpecCode(cameraCount) {
  const channel = selectNvrChannel(cameraCount)
  if (typeof channel === 'number') return String(channel)
  return '128'
}

/**
 * 根据硬盘容量获取规格编码
 */
export function getHddSpecCode(sizeTB) {
  return `${sizeTB}tb`
}

/**
 * 构建设备清单
 */
export function buildDeviceList(params) {
  const { cameraCount, resolutionId, fps, days, codecId, isMotionRecording, isContinuousRecording, isAudioRecording } = params

  const storage = calculateStorage(params)
  const hddPlan = selectHddPlan(storage.totalStorageGB)
  const nvrChannel = selectNvrChannel(cameraCount)
  const cableLength = cameraCount * CABLE_LENGTH_PER_CAMERA

  const devices = [
    {
      typeCode: 'camera',
      specCode: getCameraSpecCode(resolutionId),
      quantity: cameraCount,
      name: '网络摄像机',
      spec: resolutionBitrates[resolutionId].name
    },
    {
      typeCode: 'nvr',
      specCode: getNvrSpecCode(cameraCount),
      quantity: 1,
      name: '网络硬盘录像机',
      spec: `${nvrChannel}路`
    },
    {
      typeCode: 'hdd',
      specCode: getHddSpecCode(hddPlan.sizeTB),
      quantity: hddPlan.count,
      name: '监控专用硬盘',
      spec: `${hddPlan.sizeTB}TB`
    },
    {
      typeCode: 'cable',
      specCode: null,
      quantity: cableLength,
      name: '六类网络双绞线',
      spec: '六类'
    },
    {
      typeCode: 'install',
      specCode: null,
      quantity: cameraCount,
      name: '安装与调试',
      spec: '按路计费'
    }
  ]

  // 超过16路添加光纤设备
  if (cameraCount > FIBER_CONFIG.THRESHOLD) {
    const groupCount = Math.ceil(cameraCount / FIBER_CONFIG.THRESHOLD)
    FIBER_CONFIG.ITEMS.forEach(item => {
      const qty = item.id === 'fiberCable'
        ? groupCount * FIBER_CONFIG.LENGTH_PER_16_CAMERAS
        : item.defaultQty * groupCount
      devices.push({
        typeCode: item.id,
        specCode: null,
        quantity: qty,
        name: item.name,
        spec: '千兆'
      })
    })
  }

  return {
    devices,
    storage,
    hddPlan
  }
}

/**
 * 格式化存储大小
 */
export function formatStorage(sizeGB) {
  if (sizeGB < 1024) {
    return { value: sizeGB, unit: 'GB', display: sizeGB.toFixed(1) }
  } else if (sizeGB < 1024 * 1024) {
    return { value: sizeGB / 1024, unit: 'TB', display: (sizeGB / 1024).toFixed(1) }
  } else {
    return { value: sizeGB / (1024 * 1024), unit: 'PB', display: (sizeGB / (1024 * 1024)).toFixed(2) }
  }
}

/**
 * 格式化带宽
 */
export function formatBandwidth(bandwidthMbps) {
  if (bandwidthMbps < 1000) {
    return { value: bandwidthMbps, unit: 'Mbps', display: Math.round(bandwidthMbps) }
  } else {
    return { value: bandwidthMbps / 1000, unit: 'Gbps', display: (bandwidthMbps / 1000).toFixed(1) }
  }
}
