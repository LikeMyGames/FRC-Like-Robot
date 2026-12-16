'use client'
import style from "@/app/page.module.css";
import Icon from "@/components/Basic/Icon";
import Logger from "@/components/Main/Logger";
import RobotStatus from "@/components/Main/RobotStatus";
import ConnectionsPanel from "@/components/Panels/Connections/Connections";
import DrivingPanel from "@/components/Panels/Driving";
import SettingsPanel from "@/components/Panels/Settings";
import { useState, useRef, useEffect } from "react";
// import { runExe } from "./scripts/controller-loader";
import { RobotView } from "@/components/Main/RobotView";
import {
	type LoggerFilter,
	type Log,
	type RobotStatus as RobotStatusType,
	type RunSettings,
	type RobotInfo,
	RobotRunSettingsContext,
	LoggerContext,
	LoggerFilterContext,
	RobotStatusContext,
	RobotInfoContext,
} from "@/app/contexts";

type SocketData = {
	system_logger?: Log;
	robot_status?: RobotStatusType;
	run_settings?: RunSettings;
}

export default function Home() {
	const [panel, setPanel] = useState<string>("driving")
	const [robotInfo, setRobotInfo] = useState<RobotInfo>({ botNet: "ws://localhost:8080", controller: "ws://localhost:3030" } as RobotInfo)
	const robotConn = useRef<WebSocket | null>(null);
	const controllerConn = useRef<WebSocket | null>(null)
	const [runSettings, setRunSettings] = useState<RunSettings>({ mode: "teleop", enabled: false })
	const [loggerFilter, setLoggerFilter] = useState<LoggerFilter>({
		all: true,
		log: false,
		success: false,
		warn: false,
		error: false,
		pause: false,
		refresh: true,
	} as LoggerFilter)
	const [logs, setLogs] = useState<Log[]>([{ type: "warn", message: "if Robot Websocket connection is not attempted, press the logger window rehresh button" }] as Log[])
	const newLogs = useRef<Log[]>(logs)
	const [robotStat, setRobotStat] = useState<RobotStatusType>({
		comms: false,
		code: false,
		joy: false,
		message: "TeleOperated Disabled",
		bat_p: 50,
		bat_v: 12.00
	} as RobotStatusType)
	const newRobotStat = useRef<RobotStatusType>(robotStat)
	const socketMessages = useRef<SocketData[]>([] as SocketData[])
	const lastSocketMessage = useRef<SocketData>({} as SocketData)

	const resetLogs = () => {
		newLogs.current = []
		setLogs([] as Log[])
	}

	function SetRobotRunSettings(settings: RunSettings) {
		if (settings.mode != runSettings.mode && runSettings.enabled) {
			settings.enabled = false
		}
		if (robotConn.current) {
			console.log("sending run_settings change")
			robotConn.current.send(`{"run_settings":${JSON.stringify(settings)}}`)
		}
		setRunSettings(settings)
	}

	// const SetRobotRunSettings = useCallback((settings: RunSettings) => {
	// 	if (settings.mode != runSettings.mode && runSettings.enabled) {
	// 		settings.enabled = false
	// 	}
	// 	if (robotConn.current) {
	// 		console.log("sending run_settings change")
	// 		robotConn.current.send(`{"run_settings":${JSON.stringify(settings)}}`)
	// 	}
	// 	setRunSettings(settings)
	// })

	useEffect(() => {
		function addLog(log: Log) {
			newLogs.current = [...newLogs.current, log]
			if (newLogs.current !== logs) {
				setLogs(newLogs.current)
			}
		}

		const setRobotStatus = (stat: RobotStatusType) => {
			console.log(stat)
			console.log(robotStat)
			if (stat !== robotStat) {
				newRobotStat.current = {
					...stat,
					joy: controllerConn.current != null
				} as RobotStatusType
				console.log("set roboting status")
				setRobotStat(newRobotStat.current)
			} else {
				newRobotStat.current = { ...robotStat, ...stat } as RobotStatusType
			}
		}

		if (controllerConn.current == null) {
			// runExe("./ControllerInput/ControllerInput.exe")
			console.log("attempting controller re-connect")
			controllerConn.current = new WebSocket(robotInfo.controller)

			controllerConn.current.onmessage = (event) => {
				// console.log(event.data)
				if (event.data.system_logger) {
					addLog(event.data.system_logger as Log)
				}
				if (robotConn.current && robotConn.current?.readyState == robotConn.current?.OPEN) {
					robotConn.current.send(event.data)
				}
			};

			controllerConn.current.onclose = () => {
				controllerConn.current = null
				addLog({ type: "warn", message: "controller disconnected" })
				setRobotStatus({ joy: false } as RobotStatusType)
			};

			controllerConn.current.onerror = () => {
				addLog({ type: "error", message: "Controller Websocket connection error" })
				// console.log('Controller WebSocket error:', error);
			};

			controllerConn.current.onopen = () => {
				setRobotStatus({ joy: true } as RobotStatusType)
				addLog({ type: "success", message: "Controller WebSocket connected" })
				if (controllerConn.current) {
					controllerConn.current.send(`{"message":"controller connection good"}`)
				}
			};
		}

		if (robotConn.current == null && robotInfo.botNet !== "") {
			console.log("attempting websocket re-connect")
			robotConn.current = new WebSocket("ws://" + robotInfo.botNet + ":8080");

			robotConn.current.onmessage = (event) => {
				// Handle incoming messages
				const data = JSON.parse(event.data) as SocketData;
				console.log("Most recent robot websocket data", data)
				lastSocketMessage.current = data
				socketMessages.current = [...socketMessages.current, lastSocketMessage.current]
				if (data.system_logger) {
					addLog(data.system_logger)
				}
				if (data.robot_status) {
					setRobotStatus(data.robot_status)
				}
				if (data.run_settings) {
					setRunSettings(data.run_settings)
				}
			};

			robotConn.current.onclose = () => {
				robotConn.current = null
				addLog({ type: "error", message: "Robot Websocket connection closed" })
				setRobotStatus({
					comms: false,
					code: false,
					message: "No Robot Connection",
					bat_p: 0,
					bat_v: 0
				} as RobotStatusType)
				SetRobotRunSettings({ ...runSettings, enabled: false })
				console.log('WebSocket connection closed');
			};

			robotConn.current.onerror = () => {
				addLog({ type: "error", message: "Robot Websocket connection error" })
				// console.log('WebSocket error:', error);
			};

			robotConn.current.onopen = () => {
				console.log('WebSocket connection established');
				addLog({ type: "success", message: "Robot Websocket connection established" })
				if (robotConn.current) {
					robotConn.current.send(`{"message":"GUI connected to robot"}`)
				}
				setRunSettings({ ...runSettings, enabled: false })
			};
		}

	});

	useEffect(() => {
		if (localStorage) {
			setRobotInfo({
				botNet: localStorage.getItem("BotNet") ?? "",
				controller: "ws://localhost:3030"
			})
		}
	}, []);

	return (
		<div className={style.main_container}>
			<div className={style.sidemenu}>
				<button type="button" title="Driving" className={`${style.sidemenu_button} ${panel == "driving" ? style.button_selected : ""}`} onClick={() => setPanel("driving")}>
					<Icon iconName="search_hands_free" className={style.sidemenu_button_icon} />
				</button>
				<button type="button" title="Settings" className={`${style.sidemenu_button} ${panel == "settings" ? style.button_selected : ""}`} onClick={() => setPanel("settings")}>
					<Icon iconName="settings" className={style.sidemenu_button_icon} />
				</button>
				<button type="button" title="Connections" className={`${style.sidemenu_button} ${panel == "connections" ? style.button_selected : ""}`} onClick={() => setPanel("connections")}>
					<Icon iconName="usb" className={style.sidemenu_button_icon} />
				</button>
				<button type="button" title="Robot" className={`${style.sidemenu_button} ${panel == "robot" ? style.button_selected : ""}`} onClick={() => setPanel("robot")}>
					<Icon iconName="robot" className={style.sidemenu_button_icon} />
				</button>
			</div>
			<div className={style.panel_container}>
				{
					panel == "robot" ? (<>
						<RobotView />
					</>) : (<>
						<RobotInfoContext.Provider value={[robotInfo, setRobotInfo]}>
							<h1 className={style.panel_title}>{panel}</h1>
							<div className={style.panel_item_container}>
								<RobotRunSettingsContext.Provider value={[runSettings, SetRobotRunSettings]}>
									<div className={`${style.panel_item_subpanel} ${style.replaceable_panel}`}>
										{
											panel == "driving" ? (
												<DrivingPanel />
											) : panel == "settings" ? (
												<SettingsPanel />
											) : panel == "connections" ? (
												<ConnectionsPanel />
											) : (
												<>

												</>
											)
										}
									</div>
								</RobotRunSettingsContext.Provider>
								<RobotStatusContext.Provider value={[robotStat]}>
									<RobotStatus />
								</RobotStatusContext.Provider>
							</div>
							<LoggerContext.Provider value={[logs, resetLogs]}>
								<LoggerFilterContext.Provider value={[loggerFilter, setLoggerFilter]}>
									<Logger />
								</LoggerFilterContext.Provider>
							</LoggerContext.Provider>
						</RobotInfoContext.Provider></>)
				}
			</div>
		</div >
	)
}