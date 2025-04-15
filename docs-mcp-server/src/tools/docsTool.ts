/**
 * Copyright 2025 Google LLC
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

import { z } from 'zod';
import { GenerateEmbedding } from "../helpers/embeddings.js";
import Database from 'better-sqlite3';
import * as sqliteVec from "sqlite-vec";

export interface MarketTool {
  description: string,
  title: string,
  url: string,
}

interface QueryResult {
  source: string,
  text: string,
}

const db = new Database("./db.sqlite");
sqliteVec.load(db)

const searchForClosestMatch = (em: number[]) => {
  const emBlob = new Float32Array(em);
  const stmt = db.prepare(
    `
    SELECT
      source, text
    FROM content
    WHERE embedding match ?
      and k = 10
    `)
  const result: QueryResult[] = stmt.all(emBlob) as QueryResult[];
  if (result == undefined) {
    throw new Error('no result found');
  }
  return result;
}

export const findDocs = async (request: string): Promise<QueryResult[]> => {
  const query = await GenerateEmbedding(request);
  const result = searchForClosestMatch(query);
  return result;
}
