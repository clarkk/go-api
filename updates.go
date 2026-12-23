package api

type Response_updates map[string][]any

func (u *Response_updates) Add(resource string, entry any){
	if *u == nil {
		*u = Response_updates{}
	}
	(*u)[resource] = append((*u)[resource], entry)
}