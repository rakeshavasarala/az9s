package resource

func Registry(b *Backend) map[string]Resource {
	views := []Resource{
		NewCtx(b),
		NewSub(b),
		NewRG(b),
		NewRes(b),
		NewARG(b),
		NewActivity(b),
		NewDescribe(b),
		NewVM(b),
		NewVMDisk(b),
		NewVMSS(b),
		NewVMSSInst(b),
		NewAKS(b),
		NewAKSPool(b),
		NewACR(b),
		NewACRRepo(b),
		NewACRTag(b),
	}
	m := make(map[string]Resource, len(views)*2)
	for _, v := range views {
		meta := v.Meta()
		m[meta.Name] = v
		for _, a := range meta.Aliases {
			m[a] = v
		}
	}
	return m
}

func Names(reg map[string]Resource) []string {
	seen := map[string]bool{}
	var names []string
	for _, r := range reg {
		canon := r.Meta().Name
		if seen[canon] {
			continue
		}
		seen[canon] = true
		names = append(names, canon)
	}
	return names
}
