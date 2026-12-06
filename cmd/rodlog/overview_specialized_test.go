package main

import (
 "testing"
 "github.com/rodkisten/rodlog"
)
func TestOverviewSpecialized(t *testing.T) {
 var a overviewSpecialized
 for _,e:=range []rodlog.Event{
  {Tool:rodlog.NodeTest,Text:"ℹ tests 5"},
  {Tool:rodlog.NodeTest,Text:"ℹ pass 4"},
  {Tool:rodlog.NodeTest,Text:"ℹ fail 1"},
  {Tool:rodlog.NPM,Text:"added 3 packages, removed 2 packages"},
  {Tool:rodlog.NPM,Text:"2 vulnerabilities (1 low, 1 high)"},
  {Tool:rodlog.Docker,Text:"#1 CACHED"},
  {Tool:rodlog.Docker,Text:"#2 DONE 1.0s"},
  {Tool:rodlog.Docker,Text:"#1 CACHED"},
  {Text:"    at main (app.js:1:2)"},
  {Semantic:&rodlog.BuildEvent{Label:"compile",DurationMs:12}},
 } {a.observe(e)}
 if len(a.components())!=6 || a.tests["fail"]!=1 || a.dependencies["removed"]!=2 || len(a.cache)!=2 || a.audit["total"]!=2 {t.Fatalf("unexpected components: %#v",a.components())}
}
func TestOverviewNoInventedMetrics(t *testing.T) {
 var a overviewSpecialized
 a.observe(rodlog.Event{Tool:rodlog.NPM,Text:"install finished"})
 if len(a.components())!=0 {t.Fatal("unexpected metrics")}
}
