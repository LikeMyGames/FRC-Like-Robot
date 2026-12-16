import { useEffect, useRef } from "react"
import style from "./Settings.module.css"
import { useRobotInfoContext } from "@/app/contexts"

export default function SettingsPanel() {
	const [robotInfo, setRobotInfo] = useRobotInfoContext();
	const BotNetRef = useRef<string>(robotInfo.botNet)

	function checkBotNot() {
		const oldBotnet = BotNetRef.current
		setTimeout(() => {
			if (oldBotnet != BotNetRef.current || oldBotnet == "") {
				return
			}
			console.log("New BotNet: ", BotNetRef.current)
			setRobotInfo({ ...robotInfo, botNet: BotNetRef.current })
		}, 1000)
	}

	useEffect(() => {
		console.log(robotInfo);
		if (localStorage) {
			localStorage.setItem("BotNet", robotInfo.botNet)
		}
	}, [robotInfo])

	return (
		<div className={style.settings}>
			<div className={style.settings_panel}>
				<div className={style.settings_item}>
					<h3>Bot Net</h3>
					<input placeholder={"Bot Net"} defaultValue={BotNetRef.current}
						onChange={(e) => {
							e.preventDefault();
							BotNetRef.current = e.target.value
							checkBotNot()
						}}
						onChangeCapture={(e) => {
							e.preventDefault();
							BotNetRef.current = e.currentTarget.value;
							console.log("New BotNet: ", BotNetRef.current)
							setRobotInfo({ ...robotInfo, botNet: BotNetRef.current });
						}}

					></input>
				</div>
			</div>
			<div className={style.settings_panel}>
				<h3>Practice Timings (s)</h3>
				<div className={style.settings_item}>
					<h3>Countdown</h3>
					<input placeholder={"Team #"} defaultValue={1}></input>
				</div>
				<div className={style.settings_item}>
					<h3>Autonomous</h3>
					<input placeholder={"Team #"} defaultValue={1}></input>
				</div>
				<div className={style.settings_item}>
					<h3>Delay</h3>
					<input placeholder={"Team #"} defaultValue={1}></input>
				</div>
				<div className={style.settings_item}>
					<h3>Teleop</h3>
					<input placeholder={"Team #"} defaultValue={1}></input>
				</div>
				<div className={style.settings_item}>
					<h3>Endgame</h3>
					<input placeholder={"Team #"} defaultValue={1}></input>
				</div>
			</div>
		</div >
	)
}