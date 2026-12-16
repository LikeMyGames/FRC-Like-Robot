'use client'
import { createContext, useContext, Context } from "react";

export type LoggerFilter = {
    all: boolean;
    log: boolean;
    success: boolean;
    warn: boolean;
    error: boolean;
    pause: boolean;
}

export type Log = {
    type: "log" | "success" | "warn" | "error" | "comment";
    message: string;
}

export type RobotStatus = {
    comms: boolean;
    code: boolean;
    joy: boolean;
    message: string;
    bat_p: number;
    bat_v: number;
}

export type RunSettings = {
    enabled: boolean;
    mode: string;
}

export type RobotInfo = {
    botNet: string
    controller: string
}

export const RobotRunSettingsContext: Context<[RunSettings, (value: RunSettings) => void]> = createContext<[RunSettings, (value: RunSettings) => void]>([{} as RunSettings, (value) => { console.log(value) }]);
export const LoggerContext: Context<[Log[], () => void]> = createContext<[Log[], () => void]>([[{ type: "success", message: "default message" }] as Log[], () => { }]);;
export const LoggerFilterContext: Context<[LoggerFilter, (value: LoggerFilter) => void]> = createContext<[LoggerFilter, (value: LoggerFilter) => void]>([{} as LoggerFilter, () => { }]);
export const RobotStatusContext: Context<[RobotStatus]> = createContext<[RobotStatus]>([{} as RobotStatus]);
export const RobotInfoContext: Context<[RobotInfo, (value: RobotInfo) => void]> = createContext<[RobotInfo, (value: RobotInfo) => void]>([{} as RobotInfo, () => { }])

export function useRobotRunSettingsContext(): [RunSettings, (value: RunSettings) => void] {
    return useContext(RobotRunSettingsContext);
}

export function useLoggerContext(): [Log[], () => void] {
    return useContext(LoggerContext);
}

export function useLoggerFilterContext(): [LoggerFilter, (value: LoggerFilter) => void] {
    return useContext(LoggerFilterContext);
}

export function useRobotStatusContext(): [RobotStatus] {
    return useContext(RobotStatusContext);
}

export function useRobotInfoContext(): [RobotInfo, (value: RobotInfo) => void] {
    return useContext(RobotInfoContext);
}
