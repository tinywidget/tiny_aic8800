module github.com/tinywidget/tiny_aic8800

go 1.27

require (
	github.com/soypat/lneto v0.4.1-0.20261222195253-4a1a0a057bc1
	tinygo_rk3506 v0.0.0
)

// The USB host, which isn't published.
replace tinygo_rk3506 => ../tinygo_rk3506
