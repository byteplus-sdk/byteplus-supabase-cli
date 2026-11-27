// Copyright (c) 2026 BytePlus Pte. Ltd.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// SPDX-License-Identifier: MIT

// This script applies declarative schema files to a target database and emits
// structured JSON so the Go caller can report success/failure deterministically.
import {
  applyDeclarativeSchema,
  loadDeclarativeSchema,
} from "npm:@supabase/pg-delta@1.0.0-alpha.20/declarative";

const schemaPath = Deno.env.get("SCHEMA_PATH");
const target = Deno.env.get("TARGET");

if (!schemaPath) {
  throw new Error("SCHEMA_PATH is required");
}
if (!target) {
  throw new Error("TARGET is required");
}

try {
  const content = await loadDeclarativeSchema(schemaPath);
  if (content.length === 0) {
    console.log(JSON.stringify({ status: "success", totalStatements: 0 }));
  } else {
    const result = await applyDeclarativeSchema({
      content,
      targetUrl: target,
    });
    const apply = result?.apply;
    if (!apply) {
      throw new Error("pg-delta apply returned no result");
    }
    const payload = {
      status: apply.status,
      totalStatements: result.totalStatements ?? 0,
      totalRounds: apply.totalRounds ?? 0,
      totalApplied: apply.totalApplied ?? 0,
      totalSkipped: apply.totalSkipped ?? 0,
      errors: apply.errors ?? [],
      stuckStatements: apply.stuckStatements ?? [],
      // validationErrors is populated when the final
      // check_function_bodies=on pass catches issues that didn't surface during
      // the initial apply rounds (e.g. a function body that references a
      // column whose type changed). Without surfacing this field, callers see
      // status=error with empty errors/stuckStatements and no actionable info.
      validationErrors: apply.validationErrors ?? [],
      diagnostics: result.diagnostics ?? [],
    };
    console.log(JSON.stringify(payload));
    if (apply.status !== "success") {
      throw new Error("pg-delta apply failed with status: " + apply.status);
    }
  }
} catch (e) {
  throw e instanceof Error ? e : new Error(String(e));
}
