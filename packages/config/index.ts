import { z } from 'zod';
export const positionSchema = z.enum(['GK', 'DEF', 'MID', 'FWD']);
export const registrationSchema = z.object({
  email: z.email(),
  password: z.string().min(12).max(72),
  name: z.string().trim().min(1),
  city: z.string().trim().min(1),
  adult: z.literal(true),
});
export const matchSchema = z.object({
  id: z.string().uuid(),
  title: z.string(),
  kickoff: z.iso.datetime({ offset: true }),
  minutes: z.number().int(),
  cost: z.number().int().nonnegative(),
  capacity: z.number().int(),
  players: z.number().int(),
  pitchId: z.string().uuid(),
  lat: z.number(),
  lng: z.number(),
  indoor: z.boolean(),
  hasPhoto: z.boolean(),
  organizer: z.string(),
  deadline: z.iso.datetime({ offset: true }),
  approval: z.boolean(),
  instructions: z.string(),
  state: z.string(),
  pitch: z.string(),
  city: z.string(),
  surface: z.string(),
  level: z.string(),
});
export const environmentSchema = z.object({
  DATABASE_URL: z.string().min(1),
  WEB_ORIGIN: z.url(),
  API_URL: z.url().default('http://localhost:8080'),
});

export const webEnvironmentSchema = z.object({ API_URL: z.url().default('http://localhost:8080') });
