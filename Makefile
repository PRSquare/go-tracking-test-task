BUILDDIR=build

service: ${BUILDDIR}/service
mock_server: ${BUILDDIR}/mock_server

${BUILDDIR}/service: ${BUILDDIR} service/**/*.go
	cd service && go build -o ../${BUILDDIR}/service ./...

${BUILDDIR}/mock_server: ${BUILDDIR} mock_server/**/*.go
	cd mock_server && go build -o ../${BUILDDIR}/mock_server ./...

${BUILDDIR}:
	mkdir -p ${BUILDDIR}

fmt:
	go fmt ./...
