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

import { McpServer } from "@modelcontextprotocol/sdk/server/mcp.js";
import { z } from 'zod';
import { findDocs } from "../tools/docsTool.js";
import { CallToolResult } from "@modelcontextprotocol/sdk/types.js";

const server = new McpServer({
  name: "mcpfinder",
  version: "1.0.0",
  capabilities: {
    resources: {},
    tools: {},
  }
});


server.tool(
  'find-firebase-doc',
  'used to find helpful documents related to Firebase Data Connect and how to use the Firebase data connect service',
  {
    request: z.string().describe('used as the goal the user is trying to accomplish')
  },
  async ({ request }): Promise<CallToolResult> => {
    const result = await findDocs(request);
    return {
      content: [
        {
          type: 'text',
          text: JSON.stringify({output: result})
        }
      ]
    };
  }
)

export { server };
