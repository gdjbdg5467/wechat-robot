import React from 'react';
import { Alert, Form, Input, InputNumber, Switch } from 'antd';
import ParamsGroup from '@/components/ParamsGroup';

interface IProps {
	/** 是否显示 Telegram 转发配置（仅全局设置页显示） */
	showTG?: boolean;
	/** 是否为单项设置（群聊/好友），用于提示"留空则继承全局" */
	single?: boolean;
}

/** 插件配置：盘搜 / TG 文件直链 / TG 转发。全局、群聊、好友设置页共用。 */
const PluginSettingsFields = (props: IProps) => {
	const { showTG = false, single = false } = props;
	const tipText = single
		? '开关、指令与参数留空则继承全局配置；填写后仅对当前对象生效。'
		: '此处为全局默认配置，群聊/好友设置中可单独覆盖。';

	return (
		<>
			<ParamsGroup
				title="盘搜插件 (PanSou)"
				style={{ marginTop: 10 }}
			>
				<Alert
					style={{ marginTop: 10, marginBottom: 10 }}
					type="info"
					title={single ? '留空则继承全局配置，填写后仅对当前对象生效。' : tipText}
				/>
				<Form.Item
					layout="horizontal"
					name="pansou_enabled"
					label="启用盘搜"
					valuePropName="checked"
				>
					<Switch
						unCheckedChildren="关闭"
						checkedChildren="开启"
					/>
				</Form.Item>
				<Form.Item
					layout="horizontal"
					name="pansou_command"
					label="触发指令"
					tooltip="发送消息以此指令开头即触发搜索，默认：搜索"
				>
					<Input placeholder="搜索" />
				</Form.Item>
				<Form.Item
					layout="horizontal"
					name="pansou_api"
					label="PanSou API"
					tooltip="默认 http://192.168.10.216:850/api/search"
				>
					<Input placeholder="留空使用全局/默认" />
				</Form.Item>
				<Form.Item
					layout="horizontal"
					name="pansou_types"
					label="来源白名单"
					tooltip="逗号分隔，如 quark,baidu,aliyun；留空表示全部"
				>
					<Input placeholder="留空表示全部来源" />
				</Form.Item>
			</ParamsGroup>

			<ParamsGroup
				title="TG 文件直链插件"
				style={{ marginTop: 10 }}
			>
				<Alert
					style={{ marginTop: 10, marginBottom: 10 }}
					type="info"
					title={single ? '留空则继承全局配置，填写后仅对当前对象生效。' : tipText}
				/>
				<Form.Item
					layout="horizontal"
					name="tg_direct_enabled"
					label="启用文件直链"
					valuePropName="checked"
					tooltip="引用图片/视频/文件/语音后发送指令即可生成直链"
				>
					<Switch
						unCheckedChildren="关闭"
						checkedChildren="开启"
					/>
				</Form.Item>
				<Form.Item
					layout="horizontal"
					name="tg_direct_command"
					label="触发指令"
					tooltip="引用媒体后发送此指令生成直链，默认：转直链"
				>
					<Input placeholder="转直链" />
				</Form.Item>
				{showTG && (
					<>
						<Form.Item
							layout="horizontal"
							name="tg_direct_api"
							label="上传接口地址"
							tooltip="CF FileStreamBot 上传接口，留空使用默认 https://ixvv.us.ci/api/upload"
						>
							<Input placeholder="https://ixvv.us.ci/api/upload" />
						</Form.Item>
						<Form.Item
							layout="horizontal"
							name="tg_direct_token"
							label="上传令牌"
							tooltip="上传接口鉴权令牌，留空使用内置默认值"
						>
							<Input.Password placeholder="留空使用内置默认值" />
						</Form.Item>
					</>
				)}
			</ParamsGroup>

			{showTG && (
				<ParamsGroup
					title="Telegram 转发插件 (TG)"
					style={{ marginTop: 10 }}
				>
					<Alert
						style={{ marginTop: 10, marginBottom: 10 }}
						type="info"
						title="TG 转发为后台服务，仅在全局配置。填写 CF 中转地址后飞牛无需代理即可访问 Telegram。"
					/>
					<Form.Item
						layout="horizontal"
						name="tg_forward_enabled"
						label="启用 TG 转发"
						valuePropName="checked"
					>
						<Switch
							unCheckedChildren="关闭"
							checkedChildren="开启"
						/>
					</Form.Item>
					<Form.Item
						layout="horizontal"
						name="tg_bot_token"
						label="Bot Token"
					>
						<Input.Password placeholder="Telegram Bot Token" />
					</Form.Item>
					<Form.Item
						layout="horizontal"
						name="tg_relay_url"
						label="API 中转地址"
						tooltip="走 Cloudflare Worker 中转时填写，留空则直连 api.telegram.org"
					>
						<Input placeholder="https://tg-relay.你的域名" />
					</Form.Item>
					<Form.Item
						layout="horizontal"
						name="tg_channels"
						label="转发规则"
						tooltip='JSON 数组，如 [{"channel":"@xxx","groups":["群名1","群名2"]}]'
					>
						<Input.TextArea
							rows={4}
							placeholder='[{"channel":"@channel","groups":["群名称"]}]'
						/>
					</Form.Item>
				</ParamsGroup>
			)}

			<ParamsGroup
				title="群管理插件"
				style={{ marginTop: 10 }}
			>
				<Alert
					style={{ marginTop: 10, marginBottom: 10 }}
					type="info"
					title="指令：开启授权 / 关闭授权 / 授权@某人 / 取消授权@某人 / 设管理员@某人 / 取消管理员@某人 / 权限列表 / 刷新成员。默认已授权，不阻断其他插件。"
				/>
				<Form.Item
					layout="horizontal"
					name="group_manage_enabled"
					label="启用群管理"
					valuePropName="checked"
				>
					<Switch
						unCheckedChildren="关闭"
						checkedChildren="开启"
					/>
				</Form.Item>
			</ParamsGroup>

			<ParamsGroup
				title="菜单插件"
				style={{ marginTop: 10 }}
			>
				<Alert
					style={{ marginTop: 10, marginBottom: 10 }}
					type="info"
					title={single ? '留空则继承全局配置，填写后仅对当前对象生效。' : '发「菜单」或「帮助」返回下方文本。触发词逗号分隔，留空默认：菜单、帮助、help、功能。'}
				/>
				<Form.Item
					layout="horizontal"
					name="menu_enabled"
					label="启用菜单"
					valuePropName="checked"
				>
					<Switch
						unCheckedChildren="关闭"
						checkedChildren="开启"
					/>
				</Form.Item>
				<Form.Item
					layout="horizontal"
					name="menu_command"
					label="触发词"
					tooltip="多个触发词用逗号分隔，留空使用默认：菜单、帮助、help、功能"
				>
					<Input placeholder="菜单,帮助,help,功能" />
				</Form.Item>
				<Form.Item
					layout="horizontal"
					name="menu_text"
					label="菜单文本"
					tooltip="留空使用内置默认菜单"
				>
					<Input.TextArea
						rows={8}
						placeholder="留空使用默认菜单文本"
					/>
				</Form.Item>
			</ParamsGroup>

			<ParamsGroup
				title="短视频解析插件"
				style={{ marginTop: 10 }}
			>
				<Alert
					style={{ marginTop: 10, marginBottom: 10 }}
					type="info"
					title={
						single
							? '留空则继承全局配置，填写后仅对当前对象生效。'
							: '发送抖音或视频号分享链接自动解析为无水印直链。接口为部署在 Cloudflare Workers 上的解析服务。'
					}
				/>
				<Form.Item
					layout="horizontal"
					name="douyin_parse_api"
					label="抖音解析接口"
					tooltip="CF Worker 地址，留空使用默认 https://uco.cc.cd"
				>
					<Input placeholder="https://uco.cc.cd" />
				</Form.Item>
				<Form.Item
					layout="horizontal"
					name="sph_parse_api"
					label="视频号解析接口"
					tooltip="CF Worker 地址，留空使用默认 https://sphapi.half.nyc.mn；留空即不启用视频号解析"
				>
					<Input placeholder="https://sphapi.half.nyc.mn" />
				</Form.Item>
			</ParamsGroup>

			<ParamsGroup
				title="聊天记录导出插件"
				style={{ marginTop: 10 }}
			>
				<Alert
					style={{ marginTop: 10, marginBottom: 10 }}
					type="info"
					title={
						single
							? '留空则继承全局配置，填写后仅对当前对象生效。'
							: '在会话内发送「导出聊天记录」，按提示依次选择格式与时间范围，导出完成后压缩包发回该会话。'
					}
				/>
				<Form.Item
					layout="horizontal"
					name="chat_export_enabled"
					label="启用聊天记录导出"
					valuePropName="checked"
					tooltip="关闭后该会话不再响应「导出聊天记录」，进行中的导出流程也会立即失效"
				>
					<Switch
						unCheckedChildren="关闭"
						checkedChildren="开启"
					/>
				</Form.Item>
			</ParamsGroup>

			{!single && (
				<ParamsGroup
					title="媒体体积上限"
					style={{ marginTop: 10 }}
				>
					<Alert
						style={{ marginTop: 10, marginBottom: 10 }}
						type="info"
						title="控制视频发送、OSS 转存等路径允许处理的最大文件体积。修改后立即生效，无需重启。"
					/>
					<Form.Item
						layout="horizontal"
						name="media_max_size_mb"
						label="体积上限 (MB)"
						tooltip="微信协议层本身不限制体积，视频按 200KB 分片循环上传。此处为代码自设的保护阈值，范围 1~2048。调大后大视频可正常发送，但 OSS 转存会把整个文件读进内存，请留意宿主机内存。"
						rules={[{ type: 'number', min: 1, max: 2048, message: '请输入 1~2048 之间的数值' }]}
					>
						<InputNumber
							min={1}
							max={2048}
							step={10}
							style={{ width: '100%' }}
							placeholder="200"
							addonAfter="MB"
						/>
					</Form.Item>
				</ParamsGroup>
			)}
		</>
	);
};

export default PluginSettingsFields;
