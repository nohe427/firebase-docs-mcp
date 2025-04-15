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

import vertexAI, { gemini25ProPreview0325 } from '@genkit-ai/vertexai';
import {genkit, z} from 'genkit';
import {mcpClient} from 'genkitx-mcp';

const firebaseDocsClient = mcpClient({
    name: "find-firebase-doc",
    serverProcess: {
        command: "node",
        args: ["../docs-mcp-server/build/index.js"],
    },
});

const ai = genkit({
    plugins: [
        firebaseDocsClient,
        vertexAI(
            {
                projectId:'lon-next',
                location:'us-central1',
            }
        ),
    ],
});

const flow = ai.defineFlow({
    name: "firebasedocstest",
    inputSchema: z.string(),
    outputSchema: z.string(),
}, 
async (input) => {
    const response = await ai.generate({
        model: gemini25ProPreview0325,
        prompt: input,
        tools: ["find-firebase-doc/find-firebase-doc"],
    });
    return response.text;
});

flow("how do i use mutations in Firebase data connect?").then((r) => console.log(r));