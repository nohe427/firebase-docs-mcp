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

import { GoogleGenAI } from "@google/genai";

const genAiKey = process.env.genaikey || "";
const location = process.env.location || "";
const projectId = process.env.projectId || "";

export const GenerateEmbedding = async (content: string): Promise<Array<number>> => {
  let ai: GoogleGenAI | undefined;
  if (genAiKey === "" && (location === "" && projectId === "")) {
    throw new Error('you must set a genaikey or a location and projectId env variable to continue');
  }
  if (location !== "" && projectId !== "") {
    ai = new GoogleGenAI({
      vertexai: true,
      location: location,
      project: projectId
    });
  }
  if (genAiKey !== "") {
    ai = new GoogleGenAI({
      apiKey: genAiKey,
    });
  }
  if (ai == undefined) {
    throw new Error('could not init embeddings model');
  }
  const response = await ai.models.embedContent({
    model: 'gemini-embedding-exp-03-07',
    contents: content,
    config: {
      taskType: "RETRIEVAL_QUERY",
      outputDimensionality: 3072,
    },
  });
  const embeddings = response.embeddings
  if (embeddings == undefined) {
    throw new Error('generating embeddings failed!');
  }
  const embeddingValues = embeddings[0].values || [];
  if (embeddingValues.length === 0) {
    throw new Error('empty embeddings generated');
  }
  return embeddingValues;
}

