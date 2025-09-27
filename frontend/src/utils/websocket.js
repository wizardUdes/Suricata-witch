import SockJS from 'sockjs-client'
import Stomp from 'webstomp-client'
import { getToken } from '@/utils/auth'

class WebSocketService {
  constructor() {
    this.stompClient = null
    this.connected = false
    this.subscriptions = {}
  }

  // 连接WebSocket服务器
  connect(successCallback, errorCallback) {
    // 如果已经连接，则直接返回
    if (this.connected && this.stompClient) {
      if (successCallback) successCallback()
      return
    }

    // 创建SockJS实例
    const socket = new SockJS('/api/v1/ws')
    // 创建STOMP客户端
    this.stompClient = Stomp.over(socket)
    // 禁用调试信息
    this.stompClient.debug = () => {}

    // 连接服务器
    this.stompClient.connect(
      { Authorization: 'Bearer ' + getToken() },
      frame => {
        this.connected = true
        console.log('WebSocket连接成功')
        if (successCallback) successCallback(frame)
      },
      error => {
        console.error('WebSocket连接失败:', error)
        this.connected = false
        this.stompClient = null
        if (errorCallback) errorCallback(error)
      }
    )
  }

  // 断开连接
  disconnect() {
    if (this.stompClient) {
      // 取消所有订阅
      Object.keys(this.subscriptions).forEach(topic => {
        this.unsubscribe(topic)
      })
      
      // 断开连接
      this.stompClient.disconnect()
      this.connected = false
      this.stompClient = null
      console.log('WebSocket已断开连接')
    }
  }

  // 订阅主题
  subscribe(topic, callback) {
    if (!this.connected) {
      this.connect(() => {
        this._doSubscribe(topic, callback)
      })
    } else {
      this._doSubscribe(topic, callback)
    }
  }

  // 执行订阅
  _doSubscribe(topic, callback) {
    if (!this.subscriptions[topic]) {
      const subscription = this.stompClient.subscribe(topic, message => {
        const data = JSON.parse(message.body)
        callback(data)
      })
      this.subscriptions[topic] = subscription
      console.log(`已订阅主题: ${topic}`)
    }
  }

  // 取消订阅
  unsubscribe(topic) {
    const subscription = this.subscriptions[topic]
    if (subscription) {
      subscription.unsubscribe()
      delete this.subscriptions[topic]
      console.log(`已取消订阅主题: ${topic}`)
    }
  }
}

export default new WebSocketService()