module example.com/ap1-t03/application

go 1.26.4

require example.com/ap1-t03/domain v0.0.0

require github.com/google/uuid v1.6.0 // indirect

replace example.com/ap1-t03/domain => ../domain
