import { apiGet } from './client';

export interface OpenAPIParameter {
  name: string;
  in: string;
  required: boolean;
  schema: { type: string };
}

export interface OpenAPIOperation {
  operationId: string;
  summary: string;
  tags: string[];
  parameters?: OpenAPIParameter[];
  responses: Record<string, { description: string }>;
  security?: Record<string, unknown>[];
}

export interface OpenAPIDocument {
  openapi: string;
  info: { title: string; version: string; description: string };
  paths: Record<string, Record<string, OpenAPIOperation>>;
  components: {
    securitySchemes: Record<string, unknown>;
    schemas: Record<string, unknown>;
  };
}

export function getOpenAPIDocument(): Promise<OpenAPIDocument> {
  return apiGet<OpenAPIDocument>('/openapi.json');
}
