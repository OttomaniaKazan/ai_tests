package main

import (
	"math"
	"strings"
	"testing"
)

func TestCalculateBMI(t *testing.T) {
    tests := []struct {
        name           string
        weight, height float64
        wantBMI        float64
        wantCat        string
        wantErrSub     string // substring expected in error; empty means success expected
        computeBMI     bool   // if true, compute expected BMI using formula (used for rounding test)
    }{
        {name: "normal", weight: 70, height: 1.75, wantBMI: 22.9, wantCat: "normal"},
        {name: "underweight", weight: 50, height: 1.80, wantBMI: 15.4, wantCat: "underweight"},
        {name: "overweight", weight: 85, height: 1.75, wantBMI: 27.8, wantCat: "overweight"},
        {name: "obese", weight: 100, height: 1.75, wantBMI: 32.7, wantCat: "obese"},
        {name: "bmi_exact_18_5", weight: 18.5, height: 1.0, wantBMI: 18.5, wantCat: "normal"},
        {name: "bmi_exact_25_0", weight: 25.0, height: 1.0, wantBMI: 25.0, wantCat: "overweight"},
        {name: "bmi_exact_30_0", weight: 30.0, height: 1.0, wantBMI: 30.0, wantCat: "obese"},
        {name: "err_weight_zero", weight: 0, height: 1.75, wantErrSub: "weight must be greater than 0"},
        {name: "err_weight_negative", weight: -5, height: 1.75, wantErrSub: "weight must be greater than 0"},
        {name: "err_weight_eq_1000", weight: 1000, height: 1.75, wantErrSub: "weight must be less than 1000"},
        {name: "err_weight_gt_1000", weight: 1500, height: 1.75, wantErrSub: "weight must be less than 1000"},
        {name: "err_height_zero", weight: 70, height: 0, wantErrSub: "height must be greater than 0"},
        {name: "err_height_negative", weight: 70, height: -1, wantErrSub: "height must be greater than 0"},
        {name: "err_height_eq_3", weight: 70, height: 3, wantErrSub: "height must be less than 3"},
        {name: "err_height_gt_3", weight: 70, height: 4, wantErrSub: "height must be less than 3"},
        {name: "min_valid_weight", weight: 0.1, height: 1.0, wantBMI: 0.1, wantCat: "underweight"},
        {name: "max_valid_height", weight: 100, height: 2.99, wantBMI: 11.2, wantCat: "underweight"},
        {name: "rounding_check", weight: 68.12345, height: 1.7321, computeBMI: true, wantCat: "normal"},
    }

    const tol = 0.05

    for _, tc := range tests {
        tc := tc
        t.Run(tc.name, func(t *testing.T) {
            // Arrange done by table

            // Act
            gotBMI, gotCat, err := calculateBMI(tc.weight, tc.height)

            // Assert
            if tc.wantErrSub != "" {
                if err == nil {
                    t.Fatalf("expected error containing %q, got nil", tc.wantErrSub)
                }
                if !strings.Contains(err.Error(), tc.wantErrSub) {
                    t.Fatalf("expected error containing %q, got %q", tc.wantErrSub, err.Error())
                }
                return
            }

            if err != nil {
                t.Fatalf("unexpected error: %v", err)
            }

            // compute expected BMI on demand (used for rounding correctness test)
            wantBMI := tc.wantBMI
            if tc.computeBMI {
                wantBMI = math.Round((tc.weight/(tc.height*tc.height))*10) / 10
            }

            if math.Abs(gotBMI-wantBMI) > tol {
                t.Fatalf("bmi: want %.2f, got %.2f", wantBMI, gotBMI)
            }

            if gotCat != tc.wantCat {
                t.Fatalf("category: want %q, got %q", tc.wantCat, gotCat)
            }
        })
    }
}
