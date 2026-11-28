// API contracts, mirror of backend/pkg/dto.
export type Role = 'admin' | 'viewer';

export type User = {
  id: string;
  name: string;
  email: string;
  role: Role;
}

export type LoginResponse = {
  token: string;
  expiresAt: string;
  user: User;
}

export type Session = {
  token: string;
  expiresAt: string;
  user: User;
}

export type ErrorResponse = {
  error: string;
  details?: Record<string, string>;
}

export type GPSState = {
  latitude: number;
  longitude: number;
  speedKmh: number;
  headingDeg?: number;
  accuracyM?: number;
  recordedAt: string;
}

export type FuelState = {
  liters: number;
  recordedAt: string;
}

export type TemperatureState = {
  celsius: number;
  recordedAt: string;
}

export type FuelEstimate = {
  currentLiters: number;
  consumptionLph: number;
  autonomyMinutes?: number;
  confident: boolean;
  refueledAt?: string;
  estimatedAt: string;
}

export type VehicleState = {
  vehicleId: string;
  gps?: GPSState;
  fuel?: FuelState;
  temperature?: TemperatureState;
  fuelEstimate?: FuelEstimate;
  lastSeenAt: string;
}

export type DeviceStatus = 'active' | 'inactive';

export type Device = {
  id: string;
  serial: string;
  status: DeviceStatus;
}

export type Vehicle = {
  id: string;
  name: string;
  plate: string;
  tankCapacityLiters: number;
  devices: Device[];
  state?: VehicleState;
}

export type Sensor = 'gps' | 'fuel' | 'temperature';

export type HistoryQuery = {
  sensors?: Sensor[];
  from?: string;
  to?: string;
  limit?: number;
}

export type History = {
  gps?: GPSState[];
  fuel?: FuelState[];
  temperature?: TemperatureState[];
}

export type AlertSeverity = 'warning' | 'critical';
export type AlertStatus = 'open' | 'acknowledged' | 'resolved';
export type AlertFilter = 'active' | 'all' | AlertStatus;

export type Alert = {
  id: string;
  vehicleId: string;
  type: 'low_fuel';
  severity: AlertSeverity;
  status: AlertStatus;
  message: string;
  autonomyMinutes: number;
  consumptionLph: number;
  fuelLiters: number;
  createdAt: string;
  acknowledgedAt?: string;
  acknowledgedBy?: string;
  resolvedAt?: string;
}

export type FleetEvent =
  | { type: 'vehicle.updated'; data: VehicleState }
  | { type: 'alert.created'; data: Alert }
  | { type: 'alert.updated'; data: Alert };

export type Platform = 'ios' | 'android';
