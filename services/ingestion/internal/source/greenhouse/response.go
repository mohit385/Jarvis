package greenhouse

type DepartmentResponse struct {
	Departments []Department `json:"departments"`
}

type Department struct {
	ID       int64      `json:"id"`
	Name     string     `json:"name"`
	Jobs     []JobBrief `json:"jobs"`
	ChildIDs []int64    `json:"child_ids"`
}

type JobBrief struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	AbsoluteURL string `json:"absolute_url"`
	Location    struct {
		Name string `json:"name"`
	} `json:"location"`
}

type JobDetail struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	AbsoluteURL string `json:"absolute_url"`
	Location    struct {
		Name string `json:"name"`
	} `json:"location"`
}
