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
import { StdioServerTransport } from "@modelcontextprotocol/sdk/server/stdio.js";
import { z } from 'zod';
import { server } from "./config/mcpserver.js";
import express from 'express';
import { SSEServerTransport } from "@modelcontextprotocol/sdk/server/sse.js";
// import { registerLookup } from "./tools/lookupmcp.js";
// const app = express();
// let transport: SSEServerTransport | null;

// app.get("/", (req, res) => {
//   res.send('Hi');
// })

// app.get("/sse", (req, res) => {
//   transport = new SSEServerTransport("/message", res);
//   server.connect(transport);
// });

// app.post("/message", (req, res) => {
//   if (transport) {
//     transport.handlePostMessage(req, res);
//   }
// });

// const port: number = parseInt(process.env.PORT || '8080') || 8080;
// app.listen(port, () => console.log('server running on port', port));



async function main() {
  const transport = new StdioServerTransport();
  await server.connect(transport);
  console.error("Weather MCP Server running on stdio");
}

main().catch((error) => {
  console.error("Fatal error in main():", error);
  process.exit(1);
});


