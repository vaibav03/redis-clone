package redis

import (
	"sync"
	//"fmt"
	//"net"
)

type Redis struct{
	// Port string
	Lock sync.Mutex
	data map[string][]byte 
}

type db interface{
	Put() bool
	Get() []byte
	Delete() bool
}

func ( redis *Redis) Get(key string ) []byte {
	 redis.Lock.Lock()
	 defer redis.Lock.Unlock()
	 val,_ := redis.data[key]
	 
	 return val
}
 
func ( redis *Redis) Put(key string , val []byte) bool {
	 redis.Lock.Lock()
	 defer redis.Lock.Unlock()
	 if  _,ok := redis.data[key]; ok == false{
		return false
	 }
	 redis.data[key] = val

	 return true
}

func (redis *Redis) Delete(key string) bool {
	 redis.Lock.Lock()
	 defer redis.Lock.Unlock()
	 if  _,ok := redis.data[key]; ok == false{
		return false
	 }
	 delete(redis.data,key)

	 return true
}

// func (redis *Redis) Init(port string) error {
// 	 listen , err := net.Listen("tcp", port)
// 	 if err != nil {
// 		 fmt.Println("Error starting TCP server:", err)
// 		 return err
// 	 }
// 	 defer listen.Close()
// 	 fmt.Println("TCP server listening on", port)
// 	 for{
// 	     	conn ,err := listen.Accept()
// 				if err != nil {
// 					fmt.Println("Error accepting connection:", err)
// 					continue
// 				}
// 				go redis.handleConnection(conn)
// 	 }
// }

// func (redis *Redis) handleConnection(conn net.Conn) {
// 	 defer conn.Close()
// 	 buf := make([]byte, 1024)
// 	 _,err := conn.Read(buf)
// 	 if err !=nil{
// 		 return err
// 	 }
// }