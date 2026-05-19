const BASE_URL = 'http://localhost:8080'
const UPLOAD_TIMEOUT_MS = 30000
const MAX_RETRIES = 2

async function request(method, path, data) {
  return new Promise((resolve, reject) => {
    uni.request({
      url: `${BASE_URL}${path}`,
      method,
      data,
      header: { 'Content-Type': 'application/json' },
      success(res) {
        if (res.statusCode >= 200 && res.statusCode < 300) {
          resolve(res.data)
        } else {
          reject({
            code: res.data?.code || 50003,
            message: res.data?.message || '请求失败',
            statusCode: res.statusCode
          })
        }
      },
      fail(err) {
        reject({
          code: 50003,
          message: '网络连接失败，请检查网络',
          detail: err
        })
      }
    })
  })
}

function uploadAudio(tempFilePath, duration, retries = MAX_RETRIES) {
  return new Promise((resolve, reject) => {
    const uploadTask = uni.uploadFile({
      url: `${BASE_URL}/api/v1/transcribe`,
      filePath: tempFilePath,
      name: 'audio',
      formData: {
        duration: String(duration)
      },
      timeout: UPLOAD_TIMEOUT_MS,
      success(res) {
        if (res.statusCode !== 200) {
          reject({
            code: res.data?.code || 50003,
            message: res.data?.message || '上传或处理失败',
            statusCode: res.statusCode
          })
          return
        }
        try {
          const parsed = JSON.parse(res.data)
          if (parsed.code === 0) {
            resolve(parsed.data)
          } else {
            reject({
              code: parsed.code,
              message: parsed.message || '处理失败'
            })
          }
        } catch (e) {
          reject({
            code: 50003,
            message: '服务器响应格式异常'
          })
        }
      },
      fail(err) {
        if (retries > 0) {
          console.log(`Upload failed, retrying... (${MAX_RETRIES - retries + 1}/${MAX_RETRIES})`)
          setTimeout(() => {
            uploadAudio(tempFilePath, duration, retries - 1)
              .then(resolve)
              .catch(reject)
          }, 1000)
        } else {
          reject({
            code: 50003,
            message: '上传失败，请重试'
          })
        }
      }
    })
  })
}

export const api = {
  // Cards
  listCards(page = 1, pageSize = 20, type = '') {
    let path = `/api/v1/cards?page=${page}&page_size=${pageSize}`
    if (type) path += `&type=${type}`
    return request('GET', path)
  },

  getCard(id) {
    return request('GET', `/api/v1/cards/${id}`)
  },

  updateCard(id, data) {
    return request('PATCH', `/api/v1/cards/${id}`, data)
  },

  deleteCard(id) {
    return request('DELETE', `/api/v1/cards/${id}`)
  },

  // Upload & transcribe
  transcribe(tempFilePath, duration) {
    return uploadAudio(tempFilePath, duration)
  }
}
