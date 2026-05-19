const RECORD_MAX_DURATION_SEC = 60
const RECORD_MIN_DURATION_SEC = 1

export const RecorderState = {
  IDLE: 'idle',
  RECORDING: 'recording',
  ERROR: 'error'
}

class RecorderManager {
  constructor() {
    this.state = RecorderState.IDLE
    this._manager = null
    this._timer = null
    this._duration = 0
    this._callbacks = {
      onStart: [],
      onStop: [],
      onError: [],
      onDuration: []
    }
  }

  on(event, fn) {
    if (this._callbacks[event]) {
      this._callbacks[event].push(fn)
    }
  }

  off(event, fn) {
    if (this._callbacks[event]) {
      this._callbacks[event] = this._callbacks[event].filter(f => f !== fn)
    }
  }

  _emit(event, ...args) {
    if (this._callbacks[event]) {
      this._callbacks[event].forEach(fn => fn(...args))
    }
  }

  start() {
    if (this.state === RecorderState.RECORDING) return

    this._manager = uni.getRecorderManager()
    this._duration = 0

    this._manager.onStart(() => {
      this.state = RecorderState.RECORDING
      this._emit('onStart')
      // Start duration tracking
      this._timer = setInterval(() => {
        this._duration++
        this._emit('onDuration', this._duration)
        if (this._duration >= RECORD_MAX_DURATION_SEC) {
          this.stop()
        }
      }, 1000)
    })

    this._manager.onStop(res => {
      clearInterval(this._timer)
      this.state = RecorderState.IDLE

      if (this._duration < RECORD_MIN_DURATION_SEC) {
        this._emit('onError', {
          code: 40003,
          message: '录音时间太短，请长按录制'
        })
        return
      }

      this._emit('onStop', {
        tempFilePath: res.tempFilePath,
        duration: this._duration,
        fileSize: res.fileSize
      })
    })

    this._manager.onError(err => {
      clearInterval(this._timer)
      this.state = RecorderState.IDLE

      if (err.errMsg && err.errMsg.includes('no permission')) {
        this._emit('onError', {
          code: 40101,
          message: '需要麦克风权限才能录音'
        })
      } else {
        this._emit('onError', {
          code: 50003,
          message: '录音失败，请重试'
        })
      }
    })

    this._manager.start({
      format: 'aac',
      sampleRate: 16000,
      numberOfChannels: 1,
      encodeBitRate: 24000
    })
  }

  stop() {
    if (this.state !== RecorderState.RECORDING) return
    try {
      this._manager.stop()
    } catch (e) {
      console.error('Recorder stop error:', e)
    }
  }

  isRecording() {
    return this.state === RecorderState.RECORDING
  }
}

export const recorderManager = new RecorderManager()
