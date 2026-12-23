package api

type response_updates map[string][]any

func (r *Request) Add_update(resource string, entry any){
	r.updates.add(resource, entry)
}

func (r *Request) Updates() response_updates {
	return r.updates
}

func (u *response_updates) add(resource string, entry any){
	if *u == nil {
		*u = response_updates{}
	}
	(*u)[resource] = append((*u)[resource], entry)
}