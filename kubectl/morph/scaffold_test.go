// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package morph

import (
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type deepUnknownTestSampleInput struct {
	T tftypes.Type
	V tftypes.Value
}
type deepUnknownTestSample struct {
	In  deepUnknownTestSampleInput
	Out tftypes.Value
}

func TestDeepUnknown(t *testing.T) {
	samples := map[string]deepUnknownTestSample{
		"string-nil": {
			In: deepUnknownTestSampleInput{
				T: tftypes.String,
				V: tftypes.NewValue(tftypes.String, nil),
			},
			Out: tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		},
		"object": {
			In: deepUnknownTestSampleInput{
				T: tftypes.Object{AttributeTypes: map[string]tftypes.Type{
					"kind":       tftypes.String,
					"apiVersion": tftypes.String,
					"metadata": tftypes.Object{AttributeTypes: map[string]tftypes.Type{
						"name":      tftypes.String,
						"namespace": tftypes.String,
						"labels": tftypes.Object{AttributeTypes: map[string]tftypes.Type{
							"app": tftypes.String,
						}},
					}},
				}},
				V: tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{
					"kind":       tftypes.String,
					"apiVersion": tftypes.String,
					"metadata": tftypes.Object{AttributeTypes: map[string]tftypes.Type{
						"name":      tftypes.String,
						"namespace": tftypes.String,
						"labels": tftypes.Object{AttributeTypes: map[string]tftypes.Type{
							"app": tftypes.String,
						}},
					}},
				}}, map[string]tftypes.Value{
					"kind":       tftypes.NewValue(tftypes.String, "ConfigMap"),
					"apiVersion": tftypes.NewValue(tftypes.String, "v1"),
					"metadata": tftypes.NewValue(
						tftypes.Object{AttributeTypes: map[string]tftypes.Type{
							"name":      tftypes.String,
							"namespace": tftypes.String,
							"labels": tftypes.Object{AttributeTypes: map[string]tftypes.Type{
								"app": tftypes.String,
							}},
						}},
						map[string]tftypes.Value{
							"name":      tftypes.NewValue(tftypes.String, "foo"),
							"namespace": tftypes.NewValue(tftypes.String, nil),
							"labels": tftypes.NewValue(
								tftypes.Object{AttributeTypes: map[string]tftypes.Type{
									"app": tftypes.String,
								}},
								nil,
							),
						},
					),
				}),
			},
			Out: tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{
				"kind":       tftypes.String,
				"apiVersion": tftypes.String,
				"metadata": tftypes.Object{AttributeTypes: map[string]tftypes.Type{
					"name":      tftypes.String,
					"namespace": tftypes.String,
					"labels": tftypes.Object{AttributeTypes: map[string]tftypes.Type{
						"app": tftypes.String,
					}},
				}},
			}}, map[string]tftypes.Value{
				"kind":       tftypes.NewValue(tftypes.String, "ConfigMap"),
				"apiVersion": tftypes.NewValue(tftypes.String, "v1"),
				"metadata": tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{
					"name":      tftypes.String,
					"namespace": tftypes.String,
					"labels": tftypes.Object{AttributeTypes: map[string]tftypes.Type{
						"app": tftypes.String,
					}},
				}}, map[string]tftypes.Value{
					"name":      tftypes.NewValue(tftypes.String, "foo"),
					"namespace": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
					"labels": tftypes.NewValue(
						tftypes.Object{AttributeTypes: map[string]tftypes.Type{
							"app": tftypes.String,
						}},
						map[string]tftypes.Value{
							"app": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
						},
					),
				}),
			}),
		},
		"unequal-tuples": {
			In: deepUnknownTestSampleInput{
				T: tftypes.Tuple{ElementTypes: []tftypes.Type{
					tftypes.Object{AttributeTypes: map[string]tftypes.Type{
						"first": tftypes.Tuple{ElementTypes: []tftypes.Type{
							tftypes.Object{AttributeTypes: map[string]tftypes.Type{
								"second": tftypes.Number,
							}},
						}},
					}},
				}},
				V: tftypes.NewValue(
					tftypes.Tuple{ElementTypes: []tftypes.Type{
						tftypes.Object{AttributeTypes: map[string]tftypes.Type{
							"first": tftypes.Tuple{ElementTypes: []tftypes.Type{
								tftypes.Object{AttributeTypes: map[string]tftypes.Type{
									"second": tftypes.Number,
								}},
							}},
						}},
						tftypes.Object{AttributeTypes: map[string]tftypes.Type{
							"first": tftypes.Tuple{ElementTypes: []tftypes.Type{
								tftypes.Object{AttributeTypes: map[string]tftypes.Type{
									"second": tftypes.Number,
								}},
								tftypes.Object{AttributeTypes: map[string]tftypes.Type{
									"second": tftypes.Number,
								}},
							}},
						}},
					}},
					[]tftypes.Value{
						tftypes.NewValue(
							tftypes.Object{AttributeTypes: map[string]tftypes.Type{
								"first": tftypes.Tuple{ElementTypes: []tftypes.Type{
									tftypes.Object{AttributeTypes: map[string]tftypes.Type{
										"second": tftypes.Number,
									}},
								}},
							}},
							map[string]tftypes.Value{
								"first": tftypes.NewValue(
									tftypes.Tuple{ElementTypes: []tftypes.Type{
										tftypes.Object{AttributeTypes: map[string]tftypes.Type{
											"second": tftypes.Number,
										}},
									}},
									[]tftypes.Value{
										tftypes.NewValue(
											tftypes.Object{AttributeTypes: map[string]tftypes.Type{
												"second": tftypes.Number,
											}},
											map[string]tftypes.Value{
												"second": tftypes.NewValue(tftypes.Number, 10),
											},
										),
									},
								),
							},
						),
						tftypes.NewValue(
							tftypes.Object{AttributeTypes: map[string]tftypes.Type{
								"first": tftypes.Tuple{ElementTypes: []tftypes.Type{
									tftypes.Object{AttributeTypes: map[string]tftypes.Type{
										"second": tftypes.Number,
									}},
									tftypes.Object{AttributeTypes: map[string]tftypes.Type{
										"second": tftypes.Number,
									}},
								}},
							}},
							map[string]tftypes.Value{
								"first": tftypes.NewValue(
									tftypes.Tuple{ElementTypes: []tftypes.Type{
										tftypes.Object{AttributeTypes: map[string]tftypes.Type{
											"second": tftypes.Number,
										}},
										tftypes.Object{AttributeTypes: map[string]tftypes.Type{
											"second": tftypes.Number,
										}},
									}},
									[]tftypes.Value{
										tftypes.NewValue(
											tftypes.Object{AttributeTypes: map[string]tftypes.Type{
												"second": tftypes.Number,
											}},
											map[string]tftypes.Value{
												"second": tftypes.NewValue(tftypes.Number, 10),
											},
										),
										tftypes.NewValue(
											tftypes.Object{AttributeTypes: map[string]tftypes.Type{
												"second": tftypes.Number,
											}},
											map[string]tftypes.Value{
												"second": tftypes.NewValue(tftypes.Number, 10),
											},
										),
									},
								),
							},
						),
					},
				),
			},
			Out: tftypes.NewValue(
				tftypes.Tuple{ElementTypes: []tftypes.Type{
					tftypes.Object{AttributeTypes: map[string]tftypes.Type{
						"first": tftypes.Tuple{ElementTypes: []tftypes.Type{
							tftypes.Object{AttributeTypes: map[string]tftypes.Type{
								"second": tftypes.Number,
							}},
						}},
					}},
					tftypes.Object{AttributeTypes: map[string]tftypes.Type{
						"first": tftypes.Tuple{ElementTypes: []tftypes.Type{
							tftypes.Object{AttributeTypes: map[string]tftypes.Type{
								"second": tftypes.Number,
							}},
							tftypes.Object{AttributeTypes: map[string]tftypes.Type{
								"second": tftypes.Number,
							}},
						}},
					}},
				}},
				[]tftypes.Value{
					tftypes.NewValue(
						tftypes.Object{AttributeTypes: map[string]tftypes.Type{
							"first": tftypes.Tuple{ElementTypes: []tftypes.Type{
								tftypes.Object{AttributeTypes: map[string]tftypes.Type{
									"second": tftypes.Number,
								}},
							}},
						}},
						map[string]tftypes.Value{
							"first": tftypes.NewValue(
								tftypes.Tuple{ElementTypes: []tftypes.Type{
									tftypes.Object{AttributeTypes: map[string]tftypes.Type{
										"second": tftypes.Number,
									}},
								}},
								[]tftypes.Value{
									tftypes.NewValue(
										tftypes.Object{AttributeTypes: map[string]tftypes.Type{
											"second": tftypes.Number,
										}},
										map[string]tftypes.Value{
											"second": tftypes.NewValue(tftypes.Number, 10),
										},
									),
								},
							),
						},
					),
					tftypes.NewValue(
						tftypes.Object{AttributeTypes: map[string]tftypes.Type{
							"first": tftypes.Tuple{ElementTypes: []tftypes.Type{
								tftypes.Object{AttributeTypes: map[string]tftypes.Type{
									"second": tftypes.Number,
								}},
								tftypes.Object{AttributeTypes: map[string]tftypes.Type{
									"second": tftypes.Number,
								}},
							}},
						}},
						map[string]tftypes.Value{
							"first": tftypes.NewValue(
								tftypes.Tuple{ElementTypes: []tftypes.Type{
									tftypes.Object{AttributeTypes: map[string]tftypes.Type{
										"second": tftypes.Number,
									}},
									tftypes.Object{AttributeTypes: map[string]tftypes.Type{
										"second": tftypes.Number,
									}},
								}},
								[]tftypes.Value{
									tftypes.NewValue(
										tftypes.Object{AttributeTypes: map[string]tftypes.Type{
											"second": tftypes.Number,
										}},
										map[string]tftypes.Value{
											"second": tftypes.NewValue(tftypes.Number, 10),
										},
									),
									tftypes.NewValue(
										tftypes.Object{AttributeTypes: map[string]tftypes.Type{
											"second": tftypes.Number,
										}},
										map[string]tftypes.Value{
											"second": tftypes.NewValue(tftypes.Number, 10),
										},
									),
								},
							),
						},
					),
				},
			),
		},
	}
	for n, s := range samples {
		t.Run(n, func(t *testing.T) {
			rv, err := DeepUnknown(s.In.T, s.In.V, tftypes.NewAttributePath())
			if err != nil {
				t.Logf("Conversion failed for sample '%s': %s", n, err)
				t.FailNow()
			}
			if !cmp.Equal(rv, s.Out, cmp.Exporter(func(t reflect.Type) bool { return true })) {
				t.Logf("Result doesn't match expectation for sample '%s'", n)
				t.Logf("\t Sample:\t%#v", s.In)
				t.Logf("\t Expected:\t%#v", s.Out)
				t.Logf("\t Received:\t%#v", rv)
				t.Fail()
			}
		})
	}
}

// A tuple whose element carries a nested tuple that has to be broadcast.
//
// This is the shape of the Cluster API Cluster's
// spec.topology.workers.machineDeployments[*].variables.overrides: `value` is
// x-kubernetes-preserve-unknown-fields, so it resolves to DynamicPseudoType,
// and an array whose element type contains one cannot be a List -- the OpenAPI
// scaffold therefore describes it as a tuple of exactly one element. A live
// object with two overrides has to be broadcast against that, and the element
// types the recursion produces must reach the tuple that is built from them.
func TestDeepUnknownTupleElementTypesFollowValues(t *testing.T) {
	override := func(value tftypes.Type) tftypes.Type {
		return tftypes.Object{AttributeTypes: map[string]tftypes.Type{
			"name":  tftypes.String,
			"value": value,
		}}
	}

	// What the scaffold describes: one element, dynamic value.
	scaffold := tftypes.Tuple{ElementTypes: []tftypes.Type{
		tftypes.Object{AttributeTypes: map[string]tftypes.Type{
			"overrides": tftypes.Tuple{
				ElementTypes: []tftypes.Type{override(tftypes.DynamicPseudoType)},
			},
		}},
	}}

	// What the live object carries: two overrides, of different value types.
	overrides := tftypes.Tuple{ElementTypes: []tftypes.Type{
		override(tftypes.String),
		override(tftypes.Number),
	}}
	deployment := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"overrides": overrides}}
	deployments := tftypes.Tuple{ElementTypes: []tftypes.Type{deployment}}

	value := tftypes.NewValue(deployments, []tftypes.Value{
		tftypes.NewValue(deployment, map[string]tftypes.Value{
			"overrides": tftypes.NewValue(overrides, []tftypes.Value{
				tftypes.NewValue(override(tftypes.String), map[string]tftypes.Value{
					"name":  tftypes.NewValue(tftypes.String, "imageFactory"),
					"value": tftypes.NewValue(tftypes.String, "schematic"),
				}),
				tftypes.NewValue(override(tftypes.Number), map[string]tftypes.Value{
					"name":  tftypes.NewValue(tftypes.String, "replicas"),
					"value": tftypes.NewValue(tftypes.Number, 2),
				}),
			}),
		}),
	})

	got, err := DeepUnknown(scaffold, value, tftypes.NewAttributePath())
	if err != nil {
		t.Fatalf("DeepUnknown returned an error: %s", err)
	}

	// Every value is known, so nothing is replaced and the result is the input.
	if !cmp.Equal(got, value, cmp.Exporter(func(reflect.Type) bool { return true })) {
		t.Errorf("result does not match the input\n\texpected:\t%#v\n\treceived:\t%#v", value, got)
	}
}
