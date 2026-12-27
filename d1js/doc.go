// Package d1js runs the batches of goichi-orm on a D1 binding in a Cloudflare
// Worker. It has something in it only when built with GOOS=js GOARCH=wasm.
//
//	db := orm.New(sqlDB, orm.D1, orm.D1Batch(d1js.Batch(cloudflare.GetBinding("DB"))))
package d1js
