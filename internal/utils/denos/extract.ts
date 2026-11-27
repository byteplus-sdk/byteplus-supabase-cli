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

import * as path from "https://deno.land/std@0.127.0/path/mod.ts";
import { readAll } from "https://deno.land/std@0.162.0/streams/conversion.ts";
import { Parser } from "https://deno.land/x/eszip@v0.30.0/mod.ts";

async function write(p: string, content: string) {
  await Deno.mkdir(path.dirname(p), { recursive: true });
  await Deno.writeTextFile(p, content);
}

async function loadEszip(bytes: Uint8Array) {
  const parser = await Parser.createInstance();
  const specifiers = await parser.parseBytes(bytes);
  await parser.load();
  return { parser, specifiers };
}

async function extractEszip(
  destPath: string,
  entrypointUrl: string,
  parser: Parser,
  specifiers: string[],
) {
  const entrypointPath = path.fromFileUrl(entrypointUrl);
  const basePath = path.dirname(entrypointPath);
  for (const specifier of specifiers) {
    // skip remote dependencies
    if (!specifier.startsWith("file:")) {
      continue;
    }
    console.error(specifier);
    const module = await parser.getModuleSource(specifier);
    const absPath = path.fromFileUrl(specifier);
    const relPath = path.relative(basePath, absPath);
    const dest = path.join(destPath, relPath);
    console.info(path.resolve(dest));
    await write(dest, module);
  }
}

async function extractSource(destPath: string, entrypointUrl: string) {
  const buf = await readAll(Deno.stdin);

  const { parser, specifiers } = await loadEszip(buf);
  await extractEszip(destPath, entrypointUrl, parser, specifiers);
}

extractSource(...Deno.args);
