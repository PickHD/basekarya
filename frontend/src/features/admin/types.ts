export interface Employee {
  id: number;
  full_name: string;
  nik: string;
  username: string;
  department_id: number;
  department_name: string;
  shift_id: number;
  shift_name: string;
  role_id: string;
  base_salary: number;
  email: string;
  position: string;
  marital_status: string;
  dependents_count: number;
  join_date?: string | null;
  last_working_date?: string | null;
}

export interface AttendanceRecap {
  id: number;
  date: string;
  employee_name: string;
  nik: string;
  department: string;
  shift: string;
  check_in_time: string;
  check_out_time: string;
  status: string;
  work_duration: string;
}

export interface CreateEmployeePayload {
  full_name: string;
  nik: string;
  department_id: number;
  shift_id: number;
  role_id: number;
  base_salary: number;
  email: string;
  position: string;
  marital_status: string;
  dependents_count: number;
  /** YYYY-MM-DD, empty to clear. Only used when editing. */
  join_date?: string;
  last_working_date?: string;
}

export interface LookupItem {
  id: number;
  name: string;
}

export interface DashboardStats {
  total_employees: number;
  present_today: number;
  late_today: number;
  absent_today: number;
}
