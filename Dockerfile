FROM golang:1.27.5-alpine AS build
WORKDIR /mtg-price-checker
# Copy dependencies list
COPY api ./api
WORKDIR /mtg-price-checker/api
RUN go mod download -x
# Build
RUN env GOOS=linux GOARCH=amd64 go build -tags lambda.norpc -ldflags="-s -w" -o main cmd/main.go

# Copy artifacts to a clean image
FROM gcr.io/distroless/static-debian13@sha256:4c2cd1dee442c9a99924a378c7c126fac8fef14771579ef567c3f2bdd7a5122a AS final
#FROM public.ecr.aws/lambda/provided:al2023
COPY --from=build /mtg-price-checker/api/main /main
ENTRYPOINT [ "/main" ]
