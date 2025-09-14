fmt:
	gci write --skip-generated -s standard -s default \
		-s "prefix(github.com/ocuprum/spy-cat-agency)" \
		-s blank -s dot .
	gofumpt -l -w .

lint: 
	golangci-lint run -v